// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDiagnosticResultsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDiagnosticResults(v []*ListDiagnosticResultsResponseBodyDiagnosticResults) *ListDiagnosticResultsResponseBody
	GetDiagnosticResults() []*ListDiagnosticResultsResponseBodyDiagnosticResults
	SetMaxResults(v int64) *ListDiagnosticResultsResponseBody
	GetMaxResults() *int64
	SetNextToken(v string) *ListDiagnosticResultsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListDiagnosticResultsResponseBody
	GetRequestId() *string
}

type ListDiagnosticResultsResponseBody struct {
	// The diagnostic information.
	DiagnosticResults []*ListDiagnosticResultsResponseBodyDiagnosticResults `json:"DiagnosticResults,omitempty" xml:"DiagnosticResults,omitempty" type:"Repeated"`
	// The maximum number of entries to return on each page during paging in a paged query. Valid values: 1 to 100. If you do not specify this parameter in the Settings, the default value is 10. If the specified value is greater than 100, the value 100 is used.
	//
	// example:
	//
	// 20
	MaxResults *int64 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The NextToken value for the next page. Include this value in the request to query the next page.
	//
	// example:
	//
	// a3f2224a5ec7224116c4f5246120****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// AC4F0004-7BCE-52E0-891B-CAC7D64E3368
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListDiagnosticResultsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDiagnosticResultsResponseBody) GoString() string {
	return s.String()
}

func (s *ListDiagnosticResultsResponseBody) GetDiagnosticResults() []*ListDiagnosticResultsResponseBodyDiagnosticResults {
	return s.DiagnosticResults
}

func (s *ListDiagnosticResultsResponseBody) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *ListDiagnosticResultsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDiagnosticResultsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDiagnosticResultsResponseBody) SetDiagnosticResults(v []*ListDiagnosticResultsResponseBodyDiagnosticResults) *ListDiagnosticResultsResponseBody {
	s.DiagnosticResults = v
	return s
}

func (s *ListDiagnosticResultsResponseBody) SetMaxResults(v int64) *ListDiagnosticResultsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListDiagnosticResultsResponseBody) SetNextToken(v string) *ListDiagnosticResultsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListDiagnosticResultsResponseBody) SetRequestId(v string) *ListDiagnosticResultsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDiagnosticResultsResponseBody) Validate() error {
	if s.DiagnosticResults != nil {
		for _, item := range s.DiagnosticResults {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDiagnosticResultsResponseBodyDiagnosticResults struct {
	// The ID of the cluster.
	//
	// example:
	//
	// i11857814169474524****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The name of the cluster.
	//
	// example:
	//
	// pjlab-lingjun
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The time when the diagnostic task was created. The time follows the ISO 8601 standard. Z in the example indicates UTC.
	//
	// example:
	//
	// 2024-01-15T02:01:12Z
	CreationTime *string `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// The diagnostic content. For example, in the network diagnostic type, the diagnostic content includes static configuration checks and dynamic runtime checks.
	//
	// example:
	//
	// Test diagnostic information
	DiagContent *string `json:"DiagContent,omitempty" xml:"DiagContent,omitempty"`
	// The diagnostic ID.
	//
	// example:
	//
	// 123
	DiagId *string `json:"DiagId,omitempty" xml:"DiagId,omitempty"`
	// The diagnostic result, which indicates success or failure.
	//
	// example:
	//
	// Success
	DiagResult *string `json:"DiagResult,omitempty" xml:"DiagResult,omitempty"`
	// The time when the diagnostic task was completed. The time follows the ISO 8601 standard. Z in the example indicates UTC.
	//
	// example:
	//
	// 2024-10-16T02:04Z
	FinishedTime *string `json:"FinishedTime,omitempty" xml:"FinishedTime,omitempty"`
	// The ID of the resource.
	//
	// example:
	//
	// e01-cn-bl03ofg6****
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The service name.
	//
	// example:
	//
	// proxy-rps.mos.csvw.com
	ServerName *string `json:"ServerName,omitempty" xml:"ServerName,omitempty"`
	// The governance status.
	//
	// example:
	//
	// succeed
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListDiagnosticResultsResponseBodyDiagnosticResults) String() string {
	return dara.Prettify(s)
}

func (s ListDiagnosticResultsResponseBodyDiagnosticResults) GoString() string {
	return s.String()
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) GetClusterId() *string {
	return s.ClusterId
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) GetClusterName() *string {
	return s.ClusterName
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) GetCreationTime() *string {
	return s.CreationTime
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) GetDiagContent() *string {
	return s.DiagContent
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) GetDiagId() *string {
	return s.DiagId
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) GetDiagResult() *string {
	return s.DiagResult
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) GetFinishedTime() *string {
	return s.FinishedTime
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) GetResourceId() *string {
	return s.ResourceId
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) GetServerName() *string {
	return s.ServerName
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) GetStatus() *string {
	return s.Status
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) SetClusterId(v string) *ListDiagnosticResultsResponseBodyDiagnosticResults {
	s.ClusterId = &v
	return s
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) SetClusterName(v string) *ListDiagnosticResultsResponseBodyDiagnosticResults {
	s.ClusterName = &v
	return s
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) SetCreationTime(v string) *ListDiagnosticResultsResponseBodyDiagnosticResults {
	s.CreationTime = &v
	return s
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) SetDiagContent(v string) *ListDiagnosticResultsResponseBodyDiagnosticResults {
	s.DiagContent = &v
	return s
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) SetDiagId(v string) *ListDiagnosticResultsResponseBodyDiagnosticResults {
	s.DiagId = &v
	return s
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) SetDiagResult(v string) *ListDiagnosticResultsResponseBodyDiagnosticResults {
	s.DiagResult = &v
	return s
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) SetFinishedTime(v string) *ListDiagnosticResultsResponseBodyDiagnosticResults {
	s.FinishedTime = &v
	return s
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) SetResourceId(v string) *ListDiagnosticResultsResponseBodyDiagnosticResults {
	s.ResourceId = &v
	return s
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) SetServerName(v string) *ListDiagnosticResultsResponseBodyDiagnosticResults {
	s.ServerName = &v
	return s
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) SetStatus(v string) *ListDiagnosticResultsResponseBodyDiagnosticResults {
	s.Status = &v
	return s
}

func (s *ListDiagnosticResultsResponseBodyDiagnosticResults) Validate() error {
	return dara.Validate(s)
}
