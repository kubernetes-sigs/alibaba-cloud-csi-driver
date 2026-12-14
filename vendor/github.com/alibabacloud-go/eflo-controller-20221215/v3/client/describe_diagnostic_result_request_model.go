// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDiagnosticResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDiagnosticId(v string) *DescribeDiagnosticResultRequest
	GetDiagnosticId() *string
}

type DescribeDiagnosticResultRequest struct {
	// The diagnostic ID. This parameter is required. If you do not specify this parameter, the API returns an error. You can obtain the ID from the response of the CreateDiagnosticTask operation when you create a diagnostic task, or by calling the ListDiagnosticResults operation to query existing diagnostic tasks.
	//
	// example:
	//
	// diag-i151942361720577788844
	DiagnosticId *string `json:"DiagnosticId,omitempty" xml:"DiagnosticId,omitempty"`
}

func (s DescribeDiagnosticResultRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDiagnosticResultRequest) GoString() string {
	return s.String()
}

func (s *DescribeDiagnosticResultRequest) GetDiagnosticId() *string {
	return s.DiagnosticId
}

func (s *DescribeDiagnosticResultRequest) SetDiagnosticId(v string) *DescribeDiagnosticResultRequest {
	s.DiagnosticId = &v
	return s
}

func (s *DescribeDiagnosticResultRequest) Validate() error {
	return dara.Validate(s)
}
