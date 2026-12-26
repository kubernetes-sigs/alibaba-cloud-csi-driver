// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeFilesystemsAssociatedHpnZonesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilesystems(v []*DescribeFilesystemsAssociatedHpnZonesRequestFilesystems) *DescribeFilesystemsAssociatedHpnZonesRequest
	GetFilesystems() []*DescribeFilesystemsAssociatedHpnZonesRequestFilesystems
	SetRegionId(v string) *DescribeFilesystemsAssociatedHpnZonesRequest
	GetRegionId() *string
}

type DescribeFilesystemsAssociatedHpnZonesRequest struct {
	// The IDs of the file systems.
	//
	// > The maximum number of elements in the collection must be less than or equal to 20.
	Filesystems []*DescribeFilesystemsAssociatedHpnZonesRequestFilesystems `json:"Filesystems,omitempty" xml:"Filesystems,omitempty" type:"Repeated"`
	// The ID of the region to which the file system belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeFilesystemsAssociatedHpnZonesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeFilesystemsAssociatedHpnZonesRequest) GoString() string {
	return s.String()
}

func (s *DescribeFilesystemsAssociatedHpnZonesRequest) GetFilesystems() []*DescribeFilesystemsAssociatedHpnZonesRequestFilesystems {
	return s.Filesystems
}

func (s *DescribeFilesystemsAssociatedHpnZonesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeFilesystemsAssociatedHpnZonesRequest) SetFilesystems(v []*DescribeFilesystemsAssociatedHpnZonesRequestFilesystems) *DescribeFilesystemsAssociatedHpnZonesRequest {
	s.Filesystems = v
	return s
}

func (s *DescribeFilesystemsAssociatedHpnZonesRequest) SetRegionId(v string) *DescribeFilesystemsAssociatedHpnZonesRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeFilesystemsAssociatedHpnZonesRequest) Validate() error {
	if s.Filesystems != nil {
		for _, item := range s.Filesystems {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeFilesystemsAssociatedHpnZonesRequestFilesystems struct {
	// The ID of the CPFS for Lingjun file system. The ID must start with `bmcpfs-`, such as bmcpfs-290w65p03ok64ya****.
	//
	// example:
	//
	// bmcpfs-290t15yn4uo8lid****
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
}

func (s DescribeFilesystemsAssociatedHpnZonesRequestFilesystems) String() string {
	return dara.Prettify(s)
}

func (s DescribeFilesystemsAssociatedHpnZonesRequestFilesystems) GoString() string {
	return s.String()
}

func (s *DescribeFilesystemsAssociatedHpnZonesRequestFilesystems) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *DescribeFilesystemsAssociatedHpnZonesRequestFilesystems) SetFileSystemId(v string) *DescribeFilesystemsAssociatedHpnZonesRequestFilesystems {
	s.FileSystemId = &v
	return s
}

func (s *DescribeFilesystemsAssociatedHpnZonesRequestFilesystems) Validate() error {
	return dara.Validate(s)
}
