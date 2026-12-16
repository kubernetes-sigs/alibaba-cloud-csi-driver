package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/proxy"
	"golang.org/x/sys/unix"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/klog/v2"
)

func Handle(conn *net.UnixConn, timeout time.Duration, seq int64) error {
	logger := klog.Background().WithValues("seq", seq)
	deadline := time.Now().Add(timeout)

	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("set deadline: %w", err)
	}
	logger.V(4).Info("Start to recvmsg")
	var req rawRequest
	fuseFd, err := recvMsgWithFd(conn, &req)
	logger = logger.WithValues("op", string(req.Header.Method))
	logger.V(4).Info("finished recvmsg", "fuseFd", fuseFd)

	// The connection keeps the timeout it was given so the answer still has a
	// window to be written; the work stops earlier. See proxy/deadline.go.
	var stated time.Time
	if req.Header.DeadlineUnixNano > 0 {
		stated = time.Unix(0, req.Header.DeadlineUnixNano)
	}
	workDeadline := proxy.ResolveWorkDeadline(time.Now(), stated, deadline)
	logger.V(4).Info("resolved work deadline", "workDeadline", workDeadline, "stated", stated)

	ctx, cancel := context.WithDeadline(context.Background(), workDeadline)
	defer cancel()
	ctx, cancelCause := context.WithCancelCause(ctx)
	ctx = klog.NewContext(ctx, logger)

	if err := conn.SetDeadline(deadline.Add(proxy.ResponseWriteWindow)); err != nil {
		logger.Error(err, "set write deadline")
	}
	go func() {
		n, err := io.Copy(io.Discard, conn)
		if n != 0 {
			logger.V(1).Info("extra data received", "n", n)
		}
		if err != nil {
			if !errors.Is(err, net.ErrClosed) {
				logger.Error(err, "read from conn")
			}
		} else {
			// EOF reached, client closed the connection, could be normal or cancelled
			err = errors.New("request cancelled")
		}
		cancelCause(err)
	}()

	var resp proxy.Response
	if err != nil {
		resp = proxy.Response{
			Error: fmt.Sprintf("read request: %v", err),
		}
	} else {
		resp = handle(ctx, &req, fuseFd)
	}
	resp.Seq = seq
	if resp.Error != "" {
		logger.Error(nil, "request failed", "err", resp.Error)
	}

	data, err := json.Marshal(resp)
	if err != nil {
		return fmt.Errorf("encode response: %w", err)
	}

	logger.V(4).Info("Start to sendmsg")
	n, err := conn.Write(append(data, proxy.MessageEnd))
	if err != nil {
		return fmt.Errorf("sendmsg: %w", err)
	}
	logger.V(2).Info("Succeeded to sendmsg", "n", n)
	return nil
}

type rawRequest struct {
	Header proxy.Header    `json:"header"`
	Body   json.RawMessage `json:"body,omitempty"`
}

// recvMsgWithFd reads a JSON message from conn and extracts the FUSE fd from OOB data if present.
// Returns fuseFd=0 when no fd is received (backward compatible with old clients).
//
// SCM_RIGHTS (the fd) is only delivered with the first ReadMsgUnix, but on a
// SOCK_STREAM socket a single client Write does not guarantee a single server
// Read receives the entire message. We therefore do a small initial ReadMsgUnix
// to capture the OOB fd, then replay the received bytes together with the rest
// of the stream through proxy.ReadMsg (json.Decoder) which handles framing.
func recvMsgWithFd(conn *net.UnixConn, req *rawRequest) (fuseFd int, err error) {
	fuseFd = 0
	// Initial buffer: only needs to capture the OOB data; the JSON payload may
	// arrive across multiple reads and proxy.ReadMsg handles that.
	const initialBufSize = 64 * 1024
	buf := make([]byte, initialBufSize)
	oob := make([]byte, unix.CmsgSpace(4)) // space for one fd

	n, oobn, _, _, err := conn.ReadMsgUnix(buf, oob)
	if err != nil {
		return -1, fmt.Errorf("readmsg: %w", err)
	}

	// Parse OOB to extract fd
	if oobn > 0 {
		scms, err := unix.ParseSocketControlMessage(oob[:oobn])
		if err == nil {
			for _, scm := range scms {
				fds, err := unix.ParseUnixRights(&scm)
				if err == nil && len(fds) > 0 {
					fuseFd = fds[0]
					for _, fd := range fds[1:] {
						_ = unix.Close(fd)
					}
					break
				}
			}
		}
	}

	// Replay the bytes already read, then continue reading from the connection.
	// proxy.ReadMsg uses json.Decoder which handles streaming/fragmented reads.
	reader := io.MultiReader(bytes.NewReader(buf[:n]), conn)
	if err := proxy.ReadMsg(reader, req); err != nil {
		if fuseFd > 0 {
			_ = unix.Close(fuseFd)
		}
		return -1, fmt.Errorf("read request message: %w", err)
	}
	return fuseFd, nil
}

// implementedMethods is what Ping advertises, so a client can tell whether this
// server is new enough for a method before it depends on one. Keep in sync with
// the switch in handle.
var implementedMethods = []proxy.Method{proxy.Mount, proxy.Unmount, proxy.Ping, proxy.Refresh}

func handle(ctx context.Context, req *rawRequest, fuseFd int) proxy.Response {
	switch req.Header.Method {
	case proxy.Mount:
		var mountReq proxy.MountRequest
		err := json.Unmarshal(req.Body, &mountReq)
		if err != nil {
			return proxy.Response{
				Error: err.Error(),
			}
		}
		err = handleMountRequest(ctx, &mountReq, fuseFd)
		if err != nil {
			// Close the received FUSE fd on mount failure to prevent fd leak.
			// When fd-passing is used, the fd was received via SCM_RIGHTS and exists
			// independently in this process's fd table — the client closing its copy
			// does NOT close ours.
			if fuseFd > 0 {
				_ = unix.Close(fuseFd)
			}
			return proxy.Response{
				Error: err.Error(),
			}
		}
	case proxy.Unmount:
		var unmountReq proxy.UnmountRequest
		err := json.Unmarshal(req.Body, &unmountReq)
		if err != nil {
			return proxy.Response{
				Error: err.Error(),
			}
		}
		err = handleUnmountRequest(ctx, &unmountReq)
		if err != nil {
			return proxy.Response{
				Error: err.Error(),
			}
		}
	case proxy.Refresh:
		var refreshReq proxy.RefreshRequest
		err := json.Unmarshal(req.Body, &refreshReq)
		if err != nil {
			return proxy.Response{
				Error: err.Error(),
			}
		}
		err = handleRefreshRequest(ctx, &refreshReq)
		if err != nil {
			return proxy.Response{
				Error: err.Error(),
			}
		}
	case proxy.Ping:
		return proxy.Response{Methods: implementedMethods}
	default:
		return proxy.Response{
			Error: proxy.ErrInvalidMethod,
		}
	}
	return proxy.Response{}
}

var cleanupNASMountsOnExit atomic.Bool

// SetCleanupNASMountsOnExit controls whether the alinas driver should
// unmount all NAS mount points when the process receives SIGTERM.
func SetCleanupNASMountsOnExit(v bool) {
	cleanupNASMountsOnExit.Store(v)
}

// CleanupNASMountsOnExit reports whether NAS mount cleanup is enabled.
func CleanupNASMountsOnExit() bool {
	return cleanupNASMountsOnExit.Load()
}

// InitNASRSAPEM controls whether the alinas driver should generate the NAS RSA
// private key (privateKey.pem) during initialization. It is set once in main
// before Init is called and read only during (single-threaded) driver
// initialization, so it needs no synchronization.
var InitNASRSAPEM bool

func Init(driverNames []string) {
	for _, name := range sets.New(driverNames...).UnsortedList() {
		if driver, ok := nameToDriver[name]; ok {
			for _, fstype := range driver.Fstypes() {
				fstypeToDriver[fstype] = driver
			}
			driver.Init()
		}
	}
}

func Terminate(driverNames []string) {
	var wg sync.WaitGroup
	for _, name := range sets.New(driverNames...).UnsortedList() {
		if driver, ok := nameToDriver[name]; ok {
			wg.Go(func() {
				driver.Terminate()
			})
		}
	}
	wg.Wait()
}
