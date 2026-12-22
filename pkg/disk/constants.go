package disk

const (
	// DISKTAGKEY1 tag
	DISKTAGKEY1 = "k8s.aliyun.com"
	// DISKTAGVALUE1 value
	DISKTAGVALUE1 = "true"
	// DISKTAGKEY2 key
	DISKTAGKEY2 = "createdby"
	// DISKTAGVALUE2 value
	DISKTAGVALUE2 = "alibabacloud-csi-plugin"
	// DISKTAGKEY3 key
	DISKTAGKEY3 = "ack.aliyun.com"
	// ECS snapshot tag from old version, keep it for compatibility
	SNAPSHOTTAGKEY1 = "force.delete.snapshot.k8s.aliyun.com"
)

// keys used in CreateVolumeRequest.Parameters and MutableParameters
const (
	DISK_TYPE              = "type"
	ESSD_PERFORMANCE_LEVEL = "performanceLevel"
	PROVISIONED_IOPS_KEY   = "provisionedIops"
	BURSTING_ENABLED_KEY   = "burstingEnabled"
	DISK_TAG_PREFIX        = "diskTags/"
	REMOVE_DISK_TAG_PREFIX = "-diskTags/"
	RESTRICT_TO_HPN_ZONE   = "restrictToHpnZone"
)

// Disk tags with special meaning for LingJun (灵骏) nodes.
const (
	// DiskTagCreatedByProduct, when set to DiskTagCreatedByProductEflo at disk
	// creation (irreversible), makes the disk attachable only to LingJun instances.
	DiskTagCreatedByProduct     = "createdByProduct"
	DiskTagCreatedByProductEflo = "eflo"
	// DiskTagAttachToHpnZone restricts the disk to a single HPN zone (e.g. "A3").
	DiskTagAttachToHpnZone = "attachToHpnZone"
)

// RestrictToHpnZone is the value of the restrictToHpnZone SC parameter.
type RestrictToHpnZone string

const (
	RestrictToHpnZoneNever  RestrictToHpnZone = "never"
	RestrictToHpnZoneAlways RestrictToHpnZone = "always"
)

// keys used in CreateSnapshotRequest.Parameters
const (
	SNAPSHOTTYPE               = "snapshotType"
	RETENTIONDAYS              = "retentionDays"
	INSTANTACCESSRETENTIONDAYS = "instantAccessRetentionDays"
	SNAPSHOTRESOURCEGROUPID    = "resourceGroupId"
	SNAPSHOT_TAG_PREFIX        = "snapshotTags/"
)

const (
	// DiskSnapshotID means snapshot id
	DiskSnapshotID = "csi.alibabacloud.com/disk-snapshot-id"
	// IAVolumeSnapshotKey tag
	IAVolumeSnapshotKey = "csi.alibabacloud.com/snapshot-ia"
	// annDiskID tag
	annDiskID = "volume.alibabacloud.com/disk-id"
	// MinimumDiskSizeInGB ...
	MinimumDiskSizeInGB = 20
	// MinimumDiskSizeInBytes ...
	MinimumDiskSizeInBytes = 21474836480

	// LastApplyKey key
	LastApplyKey = "kubectl.kubernetes.io/last-applied-configuration"
	// StorageProvisionerKey key
	StorageProvisionerKey = "volume.beta.kubernetes.io/storage-provisioner"

	// ZoneIDTag tag
	ZoneIDTag = "zone-id"

	// These are error codes of ECS OpenAPI

	DiskNotAvailable             = "InvalidDataDiskCategory" // InvalidDataDiskCategory.ValueNotSupported/NotSupported
	DiskNotAvailableVer2         = "'DataDisk.n.Category' is not valid in this region."
	DiskSizeNotAvailable1        = "InvalidDiskSize.NotSupported"             // for cloud/cloud_efficiency/cloud_ssd
	DiskSizeNotAvailable2        = "InvalidDataDiskSize.ValueNotSupported"    // for cloud_auto
	DiskPerformanceLevelNotMatch = "OperationDenied.PerformanceLevelNotMatch" // for cloud_essd
	DiskInvalidPL                = "InvalidPerformanceLevel.Malformed"
	DiskIopsLimitExceeded        = "InvalidProvisionedIops.LimitExceed"
	DiskLimitExceeded            = "InstanceDiskLimitExceeded"
	NotSupportDiskCategory       = "NotSupportDiskCategory"
	DiskNotPortable              = "DiskNotPortable"
	IdempotentParameterMismatch  = "IdempotentParameterMismatch"
	SnapshotNotFound             = "InvalidSnapshotId.NotFound"
	InstanceNotFound             = "InvalidInstanceId.NotFound"
	DiskNotFound                 = "InvalidDiskId.NotFound"
	VolumeNotFound               = "InvalidVolumeId.NotFound"

	QuotaExceed_Snapshot = "QuotaExceed.Snapshot"

	// Error codes for detach disk

	// Concurrent attach not enabled, and another disk is detaching/attaching on the same instance
	InvalidOperation_Conflict = "InvalidOperation.Conflict"
	// Concurrent attach enabled, and another disk is detaching on the same instance (current detach is not supported now)
	DisksDetachingOnEcsExceeded = "DisksDetachingOnEcsExceeded"
	// Maybe the disk is already detaching
	IncorrectDiskStatus = "IncorrectDiskStatus"

	// NeverAttached status belongs to IncorrectDiskStatus
	NeverAttached = "IncorrectDiskStatus.NeverAttached"
	// DiskCreatingSnapshot ...
	DiskCreatingSnapshot = "DiskCreatingSnapshot"
	// UserNotInTheWhiteList tag
	UserNotInTheWhiteList = "UserNotInTheWhiteList"

	// DiskHighAvail tag
	DiskHighAvail = "available"
	// MBSIZE tag
	MBSIZE = 1024 * 1024
	// GBSIZE tag
	GBSIZE = 1024 * MBSIZE
	// ZoneID ...
	ZoneID = "zoneId"

	// NodeDiskTypeLabelPrefix is the prefix for node disk type labels.
	NodeDiskTypeLabelPrefix = "node.csi.alibabacloud.com/disktype."

	// NodeDiskCountAnnotation is the annotation key for allocatable disk count,
	// written by NodeGetInfo when the labeler annotation is absent.
	NodeDiskCountAnnotation = "node.csi.alibabacloud.com/allocatable-disk"
	// MaxDiskAnnotation is written by the centralized labeler.
	// When present on a Node, NodeGetInfo uses the value directly and skips
	// all ECS OpenAPI calls, removing the need for nodes to hold credentials.
	MaxDiskAnnotation = "node.csi.alibabacloud.com/max-disk"
	// kubeNodeName ...
	kubeNodeName = "KUBE_NODE_NAME"
	// describeResourceType ...
	describeResourceType = "DataDisk"
	// NodeScheduleTag in annotations
	NodeScheduleTag = "volume.kubernetes.io/selected-node"
	// RetryMaxTimes ...
	RetryMaxTimes = 5

	labelAppendPrefix = "csi.alibabacloud.com/label-prefix/"
	annVolumeTopoKey  = "csi.alibabacloud.com/volume-topology"
	labelVolumeType   = "csi.alibabacloud.com/disktype"
	annAppendPrefix   = "csi.alibabacloud.com/annotation-prefix/"

	VolumeDeleteAutoSnapshotKey                    = "csi.alibabacloud.com/volume-delete-autosnapshot-retentiondays"
	VOLUME_DELETE_AUTO_SNAPSHOT_OP_RETENT_DAYS_KEY = "volumeDeleteSnapshotRetentionDays"

	EXT4_FSTYPE  = "ext4"
	EXT3_FSTYPE  = "ext3"
	XFS_FSTYPE   = "xfs"
	NTFS_FSTYPE  = "ntfs"
	EROFS_FSTYPE = "erofs"

	SNAPSHOT_MAX_RETENTION_DAYS = 65536
	SNAPSHOT_MIN_RETENTION_DAYS = 1

	PUBLISH_CONTEXT_SERIAL = "serialNumber"

	// DiskBdfTagKey disk bdf tag
	DiskBdfTagKey = "bdf.csi.aliyun.com"
	// DiskBdfCheckTagKey disk bdf check tag
	DiskBdfCheckTagKey = "check.bdf.csi.aliyun.com"
)
