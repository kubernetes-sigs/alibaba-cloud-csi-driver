// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSpecificationsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSpecificationsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSpecificationsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSpecificationsResponseBody) *DescribeSpecificationsResponse
	GetBody() *DescribeSpecificationsResponseBody
}

type DescribeSpecificationsResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSpecificationsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSpecificationsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponse) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSpecificationsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSpecificationsResponse) GetBody() *DescribeSpecificationsResponseBody {
	return s.Body
}

func (s *DescribeSpecificationsResponse) SetHeaders(v map[string]*string) *DescribeSpecificationsResponse {
	s.Headers = v
	return s
}

func (s *DescribeSpecificationsResponse) SetStatusCode(v int32) *DescribeSpecificationsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSpecificationsResponse) SetBody(v *DescribeSpecificationsResponseBody) *DescribeSpecificationsResponse {
	s.Body = v
	return s
}

func (s *DescribeSpecificationsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
