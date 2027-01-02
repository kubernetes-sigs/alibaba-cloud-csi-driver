//go:build !windows

package metric

import (
	"context"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	"github.com/prometheus/client_golang/prometheus"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/klog/v2"
)

var (
	counterTypeArray        = utils.CounterTypeMetricsArray
	backendCounterTypeArray = []string{"backend_throughput_counter", "backend_iops_counter", "backend_latency_counter", "backend_meta_qps_ounter", "backend_tiering_throughput_counter"}
	hotSpotArray            = utils.HotSpotMetricsArray
	mountPointStatusArray   = utils.MountpointMetricsArray
)

var (
	usFsStatLabelNames = []string{
		"client_name",
		"backend_storage",
		"bucket_name",
		"namespace",
		"pod",
		"pv",
		"mount_point",
		"file_name",
		"exit_reason"}
)

var (
	capacityBytesUsedCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "capacity_bytes_used_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	capacityBytesAvailableCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "capacity_bytes_available_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	capacityBytesTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "capacity_bytes_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	inodeBytesUsedCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "inode_bytes_used_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	inodeBytesAvailableCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "inode_bytes_available_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	inodeBytesTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "inode_bytes_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	readBytesTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "read_bytes_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	writeBytesTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "write_bytes_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	readCompletedTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "read_completed_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	writeCompletedTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "write_completed_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	readTimeMillisecondsTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "read_time_milliseconds_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	writeTimeMillisecondsTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "write_time_milliseconds_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixMkdirTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_mkdir_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixRmdirTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_rmdir_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixOpendirTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_opendir_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixReaddirTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_readdir_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixWriteTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_write_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixFlushTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_flush_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixFsyncTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_fsync_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixReleaseTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_release_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixReadTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_read_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixCreateTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_create_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixOpenTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_open_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixAccessTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_access_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixRenameTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_rename_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixChownTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_chown_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixChmodTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_chmod_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	posixTruncateTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "posix_truncate_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	ossPutObjectTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "oss_put_object_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	ossGetObjectTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "oss_get_object_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	ossHeadObjectTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "oss_head_object_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	ossDeleteObjectTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "oss_delete_object_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	ossPostObjectTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "oss_post_object_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	hotSpotReadFileTopDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "hot_spot_read_file_top"),
		".",
		usFsStatLabelNames, nil,
	)
	hotSpotWriteFileTopDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "hot_spot_write_file_top"),
		".",
		usFsStatLabelNames, nil,
	)
	hotSpotHeadFileTopDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "hot_spot_head_file_top"),
		".",
		usFsStatLabelNames, nil,
	)
)

var (
	backendReadBytesTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_read_bytes_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendWriteBytesTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_write_bytes_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendReadCompletedTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_read_completed_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendWriteCompletedTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_write_completed_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendReadTimeMillisecondsTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_read_time_milliseconds_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendWriteTimeMillisecondsTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_write_time_milliseconds_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendPosixGetAttrTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_posix_getattr_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendPosixGetModeTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_posix_getmode_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendPosixAccessTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_posix_access_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendPosixLookupTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_posix_lookup_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendPosixMknodTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_posix_mknod_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendPosixRemoveTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_posix_remove_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendPosixSetAttrTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_posix_setattr_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendPosixLinkTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_posix_link_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendPosixReadLinkTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_posix_readlink_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendPosixStatfsTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_posix_statfs_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendPosixRenameTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_posix_rename_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	backendPosixReaddirTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, "backend_posix_readdir_total_counter"),
		".",
		usFsStatLabelNames, nil,
	)
	mountRetryTotalCounterDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, utils.MetricsMountRetryCount),
		".",
		usFsStatLabelNames, nil,
	)
	mountPointStatusDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, utils.MetricsMountPointStatus),
		".",
		usFsStatLabelNames, nil,
	)
	mountPointFailoverTotalCountDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, utils.MetricsMountPointFailoverCount),
		".",
		usFsStatLabelNames, nil,
	)
	lastFuseClientExitReasonDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, utils.MetricsLastFuseClientExitReason),
		".",
		usFsStatLabelNames, nil,
	)
	recoveryDegradedDesc = prometheus.NewDesc(
		prometheus.BuildFQName(nodeNamespace, volumeSubsystem, utils.MetricsRecoveryDegraded),
		"1 if FUSE recovery was requested but unavailable on this node, 0 otherwise.",
		usFsStatLabelNames, nil,
	)
)

type fuseInfo struct {
	ClientName     string
	BackendStorage string
	BucketName     string
	Namespace      string
	PodName        string
	PodUID         string
	PvName         string
	MountPoint     string
}

// getCommonLabels returns the common label values for metrics
func (p *usFsStatCollector) getCommonLabels(fsClientInfo *fuseInfo, fileName, exitReason string) []string {
	return []string{
		fsClientInfo.ClientName,
		fsClientInfo.BackendStorage,
		fsClientInfo.BucketName,
		fsClientInfo.Namespace,
		fsClientInfo.PodName,
		fsClientInfo.PvName,
		fsClientInfo.MountPoint,
		fileName,
		exitReason,
	}
}

type usFsStatCollector struct {
	hotSpotReadFileTop                    *prometheus.Desc
	hotSpotWriteFileTop                   *prometheus.Desc
	hotSpotHeadFileTop                    *prometheus.Desc
	capacityBytesCounterDesc              capacityBytesCounterDesc
	inodeBytesCounterDesc                 inodeBytesCounterDesc
	throughputBytesCounterDesc            throughputBytesCounterDesc
	iopsCompletedCounterDesc              iopsCompletedCounterDesc
	latencyMillisecondsCounterDesc        latencyMillisecondsCounterDesc
	posixCounterDesc                      posixCounterDesc
	ossObjectCounterDesc                  ossObjectCounterDesc
	tierCounterDescs                      []typedFactorDesc
	tierCacheIOLatencyDescs               []typedFactorDesc
	tierReadLatencyDescs                  []typedFactorDesc
	cachePoolCounterDescs                 []typedFactorDesc
	backendThroughputBytesCounterDesc     backendThroughputBytesCounterDesc
	backendTieringBytesCounterDesc        backendThroughputBytesCounterDesc
	backendIOPSCompletedCounterDesc       backendIOPSCompletedCounterDesc
	backendLatencyMillisecondsCounterDesc backendLatencyMillisecondsCounterDesc
	backendPosixCounterDesc               backendPosixCounterDesc
	mountRetryTotalCounter                *typedFactorDesc
	mountPointStatus                      *typedFactorDesc
	mountPointFailoverTotalCounter        *typedFactorDesc
	lastFuseClientExitReason              *typedFactorDesc
	recoveryDegraded                      *typedFactorDesc
}

type capacityBytesCounterDesc struct {
	descs []typedFactorDesc
}
type inodeBytesCounterDesc struct {
	descs []typedFactorDesc
}

type throughputBytesCounterDesc struct {
	descs []typedFactorDesc
}

type iopsCompletedCounterDesc struct {
	descs []typedFactorDesc
}

type latencyMillisecondsCounterDesc struct {
	descs []typedFactorDesc
}

type posixCounterDesc struct {
	descs []typedFactorDesc
}

type ossObjectCounterDesc struct {
	descs []typedFactorDesc
}

type backendThroughputBytesCounterDesc struct {
	descs []typedFactorDesc
}
type backendIOPSCompletedCounterDesc struct {
	descs []typedFactorDesc
}
type backendLatencyMillisecondsCounterDesc struct {
	descs []typedFactorDesc
}
type backendPosixCounterDesc struct {
	descs []typedFactorDesc
}

func init() {
	registerCollector("fuse_stat", NewFuseStatCollector, ossDriverName, nasDriverName, bmcpfsDriverName, customfuseDriverName)
}

// NewUsFsStatCollector returns a new Collector exposing user space fs stats.
func NewFuseStatCollector() (Collector, error) {
	newTierDesc := func(name, help string, valueType prometheus.ValueType) typedFactorDesc {
		return typedFactorDesc{
			desc: prometheus.NewDesc(
				prometheus.BuildFQName(nodeNamespace, volumeSubsystem, name),
				help, usFsStatLabelNames, nil,
			),
			valueType: valueType,
		}
	}
	newCachePoolCapacityDesc := func(name, help string) typedFactorDesc {
		desc := newTierDesc(name, help, prometheus.GaugeValue)
		desc.factor = 1048576 // The daemon reports capacity in MiB.
		return desc
	}
	return &usFsStatCollector{
		hotSpotReadFileTop:  hotSpotReadFileTopDesc,
		hotSpotWriteFileTop: hotSpotWriteFileTopDesc,
		hotSpotHeadFileTop:  hotSpotHeadFileTopDesc,
		capacityBytesCounterDesc: capacityBytesCounterDesc{
			descs: []typedFactorDesc{
				{desc: capacityBytesUsedCounterDesc, valueType: prometheus.CounterValue},
				{desc: capacityBytesAvailableCounterDesc, valueType: prometheus.CounterValue},
				{desc: capacityBytesTotalCounterDesc, valueType: prometheus.CounterValue},
			},
		},
		inodeBytesCounterDesc: inodeBytesCounterDesc{
			descs: []typedFactorDesc{
				{desc: inodeBytesUsedCounterDesc, valueType: prometheus.CounterValue},
				{desc: inodeBytesAvailableCounterDesc, valueType: prometheus.CounterValue},
				{desc: inodeBytesTotalCounterDesc, valueType: prometheus.CounterValue},
			},
		},
		throughputBytesCounterDesc: throughputBytesCounterDesc{
			descs: []typedFactorDesc{
				{desc: readBytesTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: writeBytesTotalCounterDesc, valueType: prometheus.CounterValue},
			},
		},
		iopsCompletedCounterDesc: iopsCompletedCounterDesc{
			descs: []typedFactorDesc{
				{desc: readCompletedTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: writeCompletedTotalCounterDesc, valueType: prometheus.CounterValue},
			},
		},
		latencyMillisecondsCounterDesc: latencyMillisecondsCounterDesc{
			descs: []typedFactorDesc{
				{desc: readTimeMillisecondsTotalCounterDesc, valueType: prometheus.CounterValue, factor: .001},
				{desc: writeTimeMillisecondsTotalCounterDesc, valueType: prometheus.CounterValue, factor: .001},
			},
		},
		posixCounterDesc: posixCounterDesc{
			descs: []typedFactorDesc{
				{desc: posixMkdirTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixRmdirTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixOpendirTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixReaddirTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixWriteTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixFlushTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixFsyncTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixReleaseTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixReadTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixCreateTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixOpenTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixAccessTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixRenameTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixChownTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixChmodTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: posixTruncateTotalCounterDesc, valueType: prometheus.CounterValue},
			},
		},
		ossObjectCounterDesc: ossObjectCounterDesc{
			descs: []typedFactorDesc{
				{desc: ossPutObjectTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: ossGetObjectTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: ossHeadObjectTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: ossDeleteObjectTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: ossPostObjectTotalCounterDesc, valueType: prometheus.CounterValue},
			},
		},
		// Tier timing fields are already milliseconds; no conversion is needed.
		tierCounterDescs: []typedFactorDesc{
			newTierDesc("tier_read_completed_total_counter", "Total completed tier reads.", prometheus.CounterValue),
			newTierDesc("tier_read_bytes_total_counter", "Total bytes read through tier reads.", prometheus.CounterValue),
			newTierDesc("tier_read_hit_completed_total_counter", "Total completed tier reads that hit the cache.", prometheus.CounterValue),
			newTierDesc("tier_read_hit_bytes_total_counter", "Total bytes read through tier cache hits.", prometheus.CounterValue),
			newTierDesc("tier_read_miss_completed_total_counter", "Total completed tier reads that miss the cache.", prometheus.CounterValue),
			newTierDesc("tier_read_miss_bytes_total_counter", "Total bytes read through tier cache misses.", prometheus.CounterValue),
			newTierDesc("tier_direct_read_completed_total_counter", "Total completed direct tier reads.", prometheus.CounterValue),
			newTierDesc("tier_direct_read_bytes_total_counter", "Total bytes read through direct tier reads.", prometheus.CounterValue),
			newTierDesc("tier_root_read_source_completed_total_counter", "Total completed tier root source reads.", prometheus.CounterValue),
			newTierDesc("tier_root_read_source_bytes_total_counter", "Total bytes read through tier root source reads.", prometheus.CounterValue),
			newTierDesc("tier_read_prefetch_hit_completed_total_counter", "Total completed tier prefetch reads that hit the cache.", prometheus.CounterValue),
			newTierDesc("tier_read_prefetch_hit_bytes_total_counter", "Total bytes read through tier prefetch cache hits.", prometheus.CounterValue),
			newTierDesc("tier_read_prefetch_miss_completed_total_counter", "Total completed tier prefetch reads that miss the cache.", prometheus.CounterValue),
			newTierDesc("tier_read_prefetch_miss_bytes_total_counter", "Total bytes read through tier prefetch cache misses.", prometheus.CounterValue),
			newTierDesc("tier_read_time_milliseconds_total_counter", "Total tier read time in milliseconds.", prometheus.CounterValue),
			newTierDesc("tier_read_hit_time_milliseconds_total_counter", "Total tier cache hit read time in milliseconds.", prometheus.CounterValue),
			newTierDesc("tier_read_miss_time_milliseconds_total_counter", "Total tier cache miss read time in milliseconds.", prometheus.CounterValue),
			newTierDesc("tier_direct_read_time_milliseconds_total_counter", "Total direct tier read time in milliseconds.", prometheus.CounterValue),
			newTierDesc("tier_read_prefetch_hit_time_milliseconds_total_counter", "Total tier prefetch cache hit read time in milliseconds.", prometheus.CounterValue),
			newTierDesc("tier_read_prefetch_miss_time_milliseconds_total_counter", "Total tier prefetch cache miss read time in milliseconds.", prometheus.CounterValue),
		},
		tierCacheIOLatencyDescs: []typedFactorDesc{
			newTierDesc("tier_cache_io_latency_avg_milliseconds", "Recent-window average tier cache IO latency in milliseconds.", prometheus.GaugeValue),
			newTierDesc("tier_cache_io_latency_p99_milliseconds", "Recent-window 99th percentile tier cache IO latency in milliseconds.", prometheus.GaugeValue),
		},
		tierReadLatencyDescs: []typedFactorDesc{
			newTierDesc("tier_read_hit_latency_avg_milliseconds", "Average tier cache hit read latency in milliseconds.", prometheus.GaugeValue),
			newTierDesc("tier_read_hit_latency_p90_milliseconds", "90th percentile tier cache hit read latency in milliseconds.", prometheus.GaugeValue),
			newTierDesc("tier_read_hit_latency_p99_milliseconds", "99th percentile tier cache hit read latency in milliseconds.", prometheus.GaugeValue),
			newTierDesc("tier_read_miss_latency_avg_milliseconds", "Average tier cache miss read latency in milliseconds.", prometheus.GaugeValue),
			newTierDesc("tier_read_miss_latency_p90_milliseconds", "90th percentile tier cache miss read latency in milliseconds.", prometheus.GaugeValue),
			newTierDesc("tier_read_miss_latency_p99_milliseconds", "99th percentile tier cache miss read latency in milliseconds.", prometheus.GaugeValue),
			newTierDesc("tier_direct_read_latency_avg_milliseconds", "Average direct tier read latency in milliseconds.", prometheus.GaugeValue),
			newTierDesc("tier_direct_read_latency_p90_milliseconds", "90th percentile direct tier read latency in milliseconds.", prometheus.GaugeValue),
			newTierDesc("tier_direct_read_latency_p99_milliseconds", "99th percentile direct tier read latency in milliseconds.", prometheus.GaugeValue),
		},
		// Match the 12 cache_pool_counter columns. Read times are already milliseconds.
		cachePoolCounterDescs: []typedFactorDesc{
			newTierDesc("cache_pool_enabled", "1 if the cache pool is enabled, 0 otherwise.", prometheus.GaugeValue),
			newCachePoolCapacityDesc("backend_pool_quota_bytes", "Backend pool quota in bytes."),
			newCachePoolCapacityDesc("backend_pool_used_bytes", "Backend pool usage in bytes."),
			newTierDesc("compute_pool_read_completed_total_counter", "Total completed compute pool reads.", prometheus.CounterValue),
			newTierDesc("compute_pool_read_bytes_total_counter", "Total bytes read from the compute pool.", prometheus.CounterValue),
			newTierDesc("compute_pool_read_time_milliseconds_total_counter", "Total compute pool read time in milliseconds.", prometheus.CounterValue),
			newTierDesc("backend_pool_read_completed_total_counter", "Total completed backend pool reads.", prometheus.CounterValue),
			newTierDesc("backend_pool_read_bytes_total_counter", "Total bytes read from the backend pool.", prometheus.CounterValue),
			newTierDesc("backend_pool_read_time_milliseconds_total_counter", "Total backend pool read time in milliseconds.", prometheus.CounterValue),
			newTierDesc("backend_direct_read_completed_total_counter", "Total completed direct backend reads.", prometheus.CounterValue),
			newTierDesc("backend_direct_read_bytes_total_counter", "Total bytes read directly from the backend.", prometheus.CounterValue),
			newTierDesc("backend_direct_read_time_milliseconds_total_counter", "Total direct backend read time in milliseconds.", prometheus.CounterValue),
		},
		backendThroughputBytesCounterDesc: backendThroughputBytesCounterDesc{
			descs: []typedFactorDesc{
				{desc: backendReadBytesTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: backendWriteBytesTotalCounterDesc, valueType: prometheus.CounterValue},
			},
		},
		backendTieringBytesCounterDesc: backendThroughputBytesCounterDesc{
			descs: []typedFactorDesc{
				newTierDesc("backend_tiering_read_bytes_total_counter", "Total backend bytes read by successful tiering operations.", prometheus.CounterValue),
				newTierDesc("backend_tiering_write_bytes_total_counter", "Total backend bytes written by successful tiering operations.", prometheus.CounterValue),
			},
		},
		backendIOPSCompletedCounterDesc: backendIOPSCompletedCounterDesc{
			descs: []typedFactorDesc{
				{desc: backendReadCompletedTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: backendWriteCompletedTotalCounterDesc, valueType: prometheus.CounterValue},
			},
		},
		backendLatencyMillisecondsCounterDesc: backendLatencyMillisecondsCounterDesc{
			descs: []typedFactorDesc{
				{desc: backendReadTimeMillisecondsTotalCounterDesc, valueType: prometheus.CounterValue, factor: .001},
				{desc: backendWriteTimeMillisecondsTotalCounterDesc, valueType: prometheus.CounterValue, factor: .001},
			},
		},
		backendPosixCounterDesc: backendPosixCounterDesc{
			descs: []typedFactorDesc{
				{desc: backendPosixGetAttrTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: backendPosixGetModeTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: backendPosixAccessTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: backendPosixLookupTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: backendPosixMknodTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: backendPosixRemoveTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: backendPosixSetAttrTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: backendPosixLinkTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: backendPosixReadLinkTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: backendPosixStatfsTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: backendPosixRenameTotalCounterDesc, valueType: prometheus.CounterValue},
				{desc: backendPosixReaddirTotalCounterDesc, valueType: prometheus.CounterValue},
			},
		},
		mountRetryTotalCounter:         &typedFactorDesc{desc: mountRetryTotalCounterDesc, valueType: prometheus.CounterValue},
		mountPointStatus:               &typedFactorDesc{desc: mountPointStatusDesc, valueType: prometheus.GaugeValue},
		mountPointFailoverTotalCounter: &typedFactorDesc{desc: mountPointFailoverTotalCountDesc, valueType: prometheus.CounterValue},
		lastFuseClientExitReason:       &typedFactorDesc{desc: lastFuseClientExitReasonDesc, valueType: prometheus.GaugeValue},
		recoveryDegraded:               &typedFactorDesc{desc: recoveryDegradedDesc, valueType: prometheus.GaugeValue},
	}, nil
}

func (p *usFsStatCollector) postHotTopFileMetrics(hotSpotType string, fsClientInfo *fuseInfo, metricsArray []string, ch chan<- prometheus.Metric) {
	for _, metricsValue := range metricsArray {
		start := strings.LastIndex(metricsValue, ":")
		if start == -1 {
			continue
		}
		fileName := metricsValue[0:start]
		value := metricsValue[start+1:]
		valueFloat64, err := strconv.ParseFloat(value, 64)
		if err != nil {
			continue
		}
		labels := p.getCommonLabels(fsClientInfo, fileName, "")
		switch hotSpotType {
		case "hot_spot_read_file_top":
			ch <- prometheus.MustNewConstMetric(p.hotSpotReadFileTop, prometheus.GaugeValue, valueFloat64, labels...)
		case "hot_spot_write_file_top":
			ch <- prometheus.MustNewConstMetric(p.hotSpotWriteFileTop, prometheus.GaugeValue, valueFloat64, labels...)
		case "hot_spot_head_file_top":
			ch <- prometheus.MustNewConstMetric(p.hotSpotHeadFileTop, prometheus.GaugeValue, valueFloat64, labels...)
		default:
			klog.Errorf("Unknown hotSpotType:%s", hotSpotType)
		}
	}
}

func (p *usFsStatCollector) postCounterMetrics(counterType string, fsClientInfo *fuseInfo, metricsArray []string, ch chan<- prometheus.Metric) {
	if len(metricsArray) == 0 {
		return
	}

	for i, value := range metricsArray {
		if len(strings.TrimSpace(value)) == 0 {
			continue
		}
		valueFloat64, err := strconv.ParseFloat(value, 64)
		if err != nil {
			klog.Errorf("Convert value %s to float64 is failed, err:%s, counterType:%s, metricsArray:%+v", value, err, counterType, metricsArray)
			continue
		}

		labels := p.getCommonLabels(fsClientInfo, "", "")
		switch counterType {
		case "capacity_counter":
			if i >= len(p.capacityBytesCounterDesc.descs) {
				return
			}
			ch <- p.capacityBytesCounterDesc.descs[i].mustNewConstMetric(valueFloat64, labels...)
		case "inodes_counter":
			if i >= len(p.inodeBytesCounterDesc.descs) {
				return
			}
			ch <- p.inodeBytesCounterDesc.descs[i].mustNewConstMetric(valueFloat64, labels...)
		case "throughput_counter":
			if i >= len(p.throughputBytesCounterDesc.descs) {
				return
			}
			ch <- p.throughputBytesCounterDesc.descs[i].mustNewConstMetric(valueFloat64, labels...)
		case "iops_counter":
			if i >= len(p.iopsCompletedCounterDesc.descs) {
				return
			}
			ch <- p.iopsCompletedCounterDesc.descs[i].mustNewConstMetric(valueFloat64, labels...)
		case "latency_counter":
			if i >= len(p.latencyMillisecondsCounterDesc.descs) {
				return
			}
			ch <- p.latencyMillisecondsCounterDesc.descs[i].mustNewConstMetric(valueFloat64, labels...)
		case "posix_counter":
			if i >= len(p.posixCounterDesc.descs) {
				return
			}
			ch <- p.posixCounterDesc.descs[i].mustNewConstMetric(valueFloat64, labels...)
		case "oss_object_counter":
			if i >= len(p.ossObjectCounterDesc.descs) {
				return
			}
			ch <- p.ossObjectCounterDesc.descs[i].mustNewConstMetric(valueFloat64, labels...)
		default:
			klog.Errorf("Unknown counterType:%s", counterType)
		}
	}
}

func (p *usFsStatCollector) postTierCounterMetrics(fsClientInfo *fuseInfo, metricsArray []string, ch chan<- prometheus.Metric) {
	metricsArray = strings.Fields(strings.Join(metricsArray, " "))
	commonCount := len(p.tierCounterDescs)
	if len(metricsArray) < commonCount {
		return
	}

	// Only exact 22- and 29-column rows have verified latency tail schemas.
	var latencyDescs []typedFactorDesc
	switch len(metricsArray) {
	case 22:
		latencyDescs = p.tierCacheIOLatencyDescs
	case 29:
		latencyDescs = p.tierReadLatencyDescs
	}

	labels := p.getCommonLabels(fsClientInfo, "", "")
	for i, value := range metricsArray {
		var desc *typedFactorDesc
		if i < commonCount {
			desc = &p.tierCounterDescs[i]
		} else {
			if i-commonCount >= len(latencyDescs) {
				break
			}
			desc = &latencyDescs[i-commonCount]
		}
		valueFloat64, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil || math.IsNaN(valueFloat64) || math.IsInf(valueFloat64, 0) || valueFloat64 < 0 {
			continue
		}
		ch <- desc.mustNewConstMetric(valueFloat64, labels...)
	}
}

func (p *usFsStatCollector) postCachePoolCounterMetrics(fsClientInfo *fuseInfo, metricsArray []string, ch chan<- prometheus.Metric) {
	metricsArray = strings.Fields(strings.Join(metricsArray, " "))
	if len(metricsArray) < len(p.cachePoolCounterDescs) {
		return
	}

	labels := p.getCommonLabels(fsClientInfo, "", "")
	// Ignore future tail fields without changing the positions of known fields.
	for i, desc := range p.cachePoolCounterDescs {
		value := metricsArray[i]
		if i == 1 && value == strconv.FormatInt(math.MaxInt64, 10) {
			// Preserve the unlimited quota sentinel as bytes, without MiB conversion.
			desc.factor = 0
			ch <- desc.mustNewConstMetric(float64(math.MaxInt64), labels...)
			continue
		}
		valueFloat64, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(valueFloat64) || math.IsInf(valueFloat64, 0) || valueFloat64 < 0 {
			continue
		}
		if i == 0 && valueFloat64 != 0 && valueFloat64 != 1 {
			continue
		}
		if desc.factor != 0 && math.IsInf(valueFloat64*desc.factor, 0) {
			continue
		}
		ch <- desc.mustNewConstMetric(valueFloat64, labels...)
	}
}

func (p *usFsStatCollector) postBackendCounterMetrics(counterType string, fsClientInfo *fuseInfo, metricsArray []string, ch chan<- prometheus.Metric) {
	if counterType == "backend_tiering_throughput_counter" {
		metricsArray = strings.Fields(strings.Join(metricsArray, " "))
	}
	if len(metricsArray) == 0 {
		return
	}

	for i, value := range metricsArray {
		if counterType == "backend_tiering_throughput_counter" {
			if i >= len(p.backendTieringBytesCounterDesc.descs) {
				return
			}
			value = strings.TrimSpace(value)
		}
		if len(strings.TrimSpace(value)) == 0 {
			continue
		}
		valueFloat64, err := strconv.ParseFloat(value, 64)
		if err != nil {
			klog.Errorf("Convert value %s to float64 is failed, err:%s, counterType:%s, metricsArray:%+v", value, err, counterType, metricsArray)
			continue
		}
		if counterType == "backend_tiering_throughput_counter" && (math.IsNaN(valueFloat64) || math.IsInf(valueFloat64, 0) || valueFloat64 < 0) {
			continue
		}

		labels := p.getCommonLabels(fsClientInfo, "", "")
		switch counterType {
		case "backend_iops_counter":
			if i >= len(p.backendIOPSCompletedCounterDesc.descs) {
				return
			}
			ch <- p.backendIOPSCompletedCounterDesc.descs[i].mustNewConstMetric(valueFloat64, labels...)
		case "backend_latency_counter":
			if i >= len(p.backendLatencyMillisecondsCounterDesc.descs) {
				return
			}
			ch <- p.backendLatencyMillisecondsCounterDesc.descs[i].mustNewConstMetric(valueFloat64, labels...)
		case "backend_meta_qps_ounter":
			if i >= len(p.backendPosixCounterDesc.descs) {
				return
			}
			ch <- p.backendPosixCounterDesc.descs[i].mustNewConstMetric(valueFloat64, labels...)
		case "backend_throughput_counter":
			if i >= len(p.backendThroughputBytesCounterDesc.descs) {
				return
			}
			ch <- p.backendThroughputBytesCounterDesc.descs[i].mustNewConstMetric(valueFloat64, labels...)
		case "backend_tiering_throughput_counter":
			ch <- p.backendTieringBytesCounterDesc.descs[i].mustNewConstMetric(valueFloat64, labels...)
		default:
			klog.Errorf("Unknown counterType:%s", counterType)
		}
	}
}

func (p *usFsStatCollector) postMountPointStatusMetrics(statusType string, fsClientInfo *fuseInfo, metricsArray []string, ch chan<- prometheus.Metric) {
	var err error
	for _, value := range metricsArray {
		if statusType == utils.MetricsLastFuseClientExitReason {
			labels := p.getCommonLabels(fsClientInfo, "", value)
			ch <- p.lastFuseClientExitReason.mustNewConstMetric(1, labels...)
			continue
		}

		var valueFloat64 float64
		valueFloat64, err = strconv.ParseFloat(value, 64)
		if err != nil {
			klog.Errorf("Convert value %s to float64 is failed, err:%s, counterType:%s, metricsArray:%+v", value, err, statusType, metricsArray)
			continue
		}

		labels := p.getCommonLabels(fsClientInfo, "", "")
		switch statusType {
		case utils.MetricsMountRetryCount:
			ch <- p.mountRetryTotalCounter.mustNewConstMetric(valueFloat64, labels...)
		case utils.MetricsMountPointStatus:
			ch <- p.mountPointStatus.mustNewConstMetric(valueFloat64, labels...)
		case utils.MetricsMountPointFailoverCount:
			ch <- p.mountPointFailoverTotalCounter.mustNewConstMetric(valueFloat64, labels...)
		case utils.MetricsRecoveryDegraded:
			ch <- p.recoveryDegraded.mustNewConstMetric(valueFloat64, labels...)
		}
	}
}

var (
	fuseMetricDirs = map[string][]string{
		"ossfs":      {"/host/var/run/ossfs", "/var/run/ossfs"},
		"efc":        {"/host/var/run/efc", "/var/run/efc", "/run/cnfs/efc"},
		"customfuse": {"/host/var/run/customfuse", "/var/run/customfuse"},
	}
)

func getFuseMetricDirs() map[string]string {
	metricsDirs := make(map[string]string)
	for fsType, dirs := range fuseMetricDirs {
		for _, dir := range dirs {
			if utils.IsFileExisting(dir) {
				metricsDirs[fsType] = dir
				break
			}
		}
	}
	return metricsDirs
}

func (p *usFsStatCollector) Update(ctx context.Context, pvcs sets.Set[string], ch chan<- prometheus.Metric) error {
	metricDirs := getFuseMetricDirs()
	fsClientInfo := new(fuseInfo)
	for _, dir := range metricDirs {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !utils.IsFileExisting(dir) {
			continue
		}
		subdirs, err := listDirectory(dir)
		if err != nil {
			klog.ErrorS(err, "Failed to list directory", "dir", dir)
			continue
		}

		for _, subdir := range subdirs {
			if err := ctx.Err(); err != nil {
				return err
			}
			if utils.IsFileExisting(filepath.Join(dir, subdir, utils.PodInfoFile)) {
				// exclusive metrics case, subdir is podUid
				p.updateExclusiveMetrics(dir, subdir, fsClientInfo, ch)
				continue
			}
			// shared metrics case, subdir is sha256(pvname)
			p.updateSharedMetrics(dir, subdir, fsClientInfo, ch)
		}
	}
	return nil
}

func (p *usFsStatCollector) updateExclusiveMetrics(fuseMetricsDir, podUid string, fsClientInfo *fuseInfo, ch chan<- prometheus.Metric) {
	//get pod info
	podInfoArray, err := readFirstLines(filepath.Join(fuseMetricsDir, podUid, utils.PodInfoFile))
	if err != nil {
		return
	}
	//namespace pod_name uid top_number
	if len(podInfoArray) < 4 {
		return
	}
	fsClientInfo.Namespace = podInfoArray[0]
	fsClientInfo.PodName = podInfoArray[1]
	fsClientInfo.PodUID = podInfoArray[2]
	// list volume from pod
	volumeArray, err := listDirectory(filepath.Join(fuseMetricsDir, podUid))
	if err != nil {
		return
	}
	// foreach volume
	for _, volume := range volumeArray {
		volPath := filepath.Join(fuseMetricsDir, podUid, volume)
		p.postVolMetrics(volPath, fsClientInfo, ch)
	}
}

func (p *usFsStatCollector) updateSharedMetrics(fuseMetricsDir, subDir string, fsClientInfo *fuseInfo, ch chan<- prometheus.Metric) {
	// /var/run/fsType/sha256(pvname)
	volPath := filepath.Join(fuseMetricsDir, subDir)
	p.postVolMetrics(volPath, fsClientInfo, ch)
}

func (p *usFsStatCollector) postVolMetrics(volPath string, fsClientInfo *fuseInfo, ch chan<- prometheus.Metric) {
	mountPointInfoArray, err := readFirstLines(filepath.Join(volPath, utils.MountPointInfoFile))
	if err != nil {
		return
	}
	//fuse_client storage_type filesystem_id pv_name mount_point
	if len(mountPointInfoArray) < 5 {
		return
	}
	fsClientInfo.ClientName = mountPointInfoArray[0]
	fsClientInfo.BackendStorage = mountPointInfoArray[1]
	fsClientInfo.BucketName = mountPointInfoArray[2]
	fsClientInfo.PvName = mountPointInfoArray[3]
	fsClientInfo.MountPoint = mountPointInfoArray[4]
	// foreach counter metrics
	for _, counterType := range counterTypeArray {
		metricsArray, err := readFirstLines(filepath.Join(volPath, counterType))
		if err != nil {
			continue
		}
		p.postCounterMetrics(counterType, fsClientInfo, metricsArray, ch)
	}
	if metricsArray, err := readFirstLines(filepath.Join(volPath, "tier_counter")); err == nil {
		p.postTierCounterMetrics(fsClientInfo, metricsArray, ch)
	}
	if metricsArray, err := readFirstLines(filepath.Join(volPath, "cache_pool_counter")); err == nil {
		p.postCachePoolCounterMetrics(fsClientInfo, metricsArray, ch)
	}
	// foreach hot_top_file metrics
	for _, hotSpotType := range hotSpotArray {
		metricsArray, err := readFirstLines(filepath.Join(volPath, hotSpotType))
		if err != nil {
			continue
		}
		p.postHotTopFileMetrics(hotSpotType, fsClientInfo, metricsArray, ch)
	}
	// foreach backend counter metrics
	for _, backendCounterType := range backendCounterTypeArray {
		metricsArray, err := readFirstLines(filepath.Join(volPath, backendCounterType))
		if err != nil {
			continue
		}
		p.postBackendCounterMetrics(backendCounterType, fsClientInfo, metricsArray, ch)
	}
	// foreach mountpoint status related metrics
	for _, mountPointStatus := range mountPointStatusArray {
		var metricsArray []string
		if mountPointStatus == utils.MetricsLastFuseClientExitReason {
			metrics, err := readAllContent(filepath.Join(volPath, mountPointStatus))
			if err != nil {
				continue
			}
			metricsArray = []string{metrics}
		} else {
			metricsArray, err = readFirstLines(filepath.Join(volPath, mountPointStatus))
			if err != nil {
				continue
			}
		}
		p.postMountPointStatusMetrics(mountPointStatus, fsClientInfo, metricsArray, ch)
	}
}
