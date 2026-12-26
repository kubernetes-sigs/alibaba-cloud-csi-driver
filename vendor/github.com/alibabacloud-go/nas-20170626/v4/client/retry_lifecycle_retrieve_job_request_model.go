// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRetryLifecycleRetrieveJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileSystemId(v string) *RetryLifecycleRetrieveJobRequest
	GetFileSystemId() *string
	SetJobId(v string) *RetryLifecycleRetrieveJobRequest
	GetJobId() *string
}

type RetryLifecycleRetrieveJobRequest struct {
	// The ID of the file system.
	//
	// example:
	//
	// bmcpfs-xxxx
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	// The ID of the data retrieval task.
	//
	// **Scenarios**
	//
	// You can call this operation to retry a data retrieval task when the task enters the `failed` state. Common causes for a task to enter the `failed` state include:
	//
	// - Backend errors occur during data retrieval from the Infrequent Access (IA) or Archive storage class.
	//
	// - The data retrieval request times out.
	//
	// - Temporary faults in the storage layer or network exceptions.
	//
	// **Before you begin**
	//
	// Before calling this operation, call [ListLifecycleRetrieveJobs](https://www.alibabacloud.com/help/en/nas/developer-reference/api-nas-2017-06-26-listlifecycleretrievejobs) to query the task list, confirm that the target task is in the `failed` state, and obtain the JobId of the task to retry.
	//
	// This parameter is required.
	//
	// example:
	//
	// lrj-nfstest-ia-160****853-hshvw
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
}

func (s RetryLifecycleRetrieveJobRequest) String() string {
	return dara.Prettify(s)
}

func (s RetryLifecycleRetrieveJobRequest) GoString() string {
	return s.String()
}

func (s *RetryLifecycleRetrieveJobRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *RetryLifecycleRetrieveJobRequest) GetJobId() *string {
	return s.JobId
}

func (s *RetryLifecycleRetrieveJobRequest) SetFileSystemId(v string) *RetryLifecycleRetrieveJobRequest {
	s.FileSystemId = &v
	return s
}

func (s *RetryLifecycleRetrieveJobRequest) SetJobId(v string) *RetryLifecycleRetrieveJobRequest {
	s.JobId = &v
	return s
}

func (s *RetryLifecycleRetrieveJobRequest) Validate() error {
	return dara.Validate(s)
}
