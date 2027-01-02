# BMCPFS Helm Integration Guide

## Overview

This guide provides instructions for deploying and using BMCPFS through Helm charts in Kubernetes environments. BMCPFS supports **static provisioning only** - you must pre-create the Cloud Parallel File System in Alibaba Cloud before using it with Kubernetes.

## Features

- **High-Performance Parallel File System**: Optimized for high I/O workloads
- **Dual Network Support**: VSC for high performance, VPC for compatibility
- **Shared Access**: ReadWriteMany support for multi-node concurrent access
- **Lingjun Infrastructure Optimization**: Automatic node type detection and network optimization

## Prerequisites

### Infrastructure Requirements

1. **Kubernetes Cluster**: Version 1.20 or higher
2. **Helm**: Version 3.0 or higher
3. **Network Infrastructure**:
   - Lingjun infrastructure with VSC networking (recommended for optimal performance)
   - Standard VPC infrastructure (fallback support)
4. **BMCPFS**: Pre-created Cloud Parallel File System in Alibaba Cloud, submit a ticket to enable bmcpfs openapi.
5. **Lingjun Infrastructure**: Lingjun nodes must be initialized with BMCPFS before CSI driver usage

### Authentication Requirements

- Proper RAM roles for accessing Alibaba Cloud APIs, and configure permissions to access NAS and EFLO services. The required permissions list is as follows, and the secret key with this permission needs to be associated with csi-provisioner.

```json
{
  "Version": "1",
  "Statement": [
    {
      "Action": [
        "nas:DescribeFileSystems",
        "nas:DescribeMountTargets",
        "nas:CreateMountTarget",
        "nas:DeleteMountTarget",
        "nas:ModifyMountTarget",
        "nas:DescribeProtocolMountTarget",
        "nas:AttachVscToFilesystems",
        "nas:DetachVscFromFilesystems",
        "nas:DescribeFilesystemsVscAttachInfo",
        "nas:DescribeAccessPoints"
      ],
      "Resource": [
        "*"
      ],
      "Effect": "Allow"
    },
    {
      "Effect": "Allow",
      "Action": [
        "eflo:CreateVsc",
        "eflo:DescribeVsc",
        "eflo:ListVscs"
      ],
      "Resource": "*"
    }
  ]
}
```

## Installation

### Step 1: Prepare Configuration

Create a custom values file for your environment. For Lingjun infrastructure deployment:

```bash
# Create values-custom.yaml based on Lingjun profile
cat > values-custom.yaml << EOF
csi:
  bmcpfs:
    enabled: true
    controller:
      enabled: true
  disk:
    enabled: false  # Disable other storage types
  nas:
    enabled: false
  oss:
    enabled: false

deploy:
  regionID: "cn-hangzhou"  # Your region
  ramToken: v2
  ecs: false  # For Lingjun bare metal
  accessKey:
    enabled: true
    secretName: alibaba-addon-secret # Alibaba Cloud secret key for accessing openapi, permissions listed above
    idKey: access-key-id # access-key-id in secret
    secretKey: access-key-secret # access-key-secret in secret
  newProvisionerToken: false

controller:
  enabled: true
  replicas: 2

images:
  controller:
    repo: acs/csi-plugin
    tag: "v1.33.4-576836c-aliyun"
  plugin:
    repo: acs/csi-plugin
    tag: "v1.33.4-576836c-aliyun"
EOF
```

### Step 2: Install the CSI Driver

```bash
helm install bmcpfs-csi-driver \
  ./deploy/charts/alibaba-cloud-csi-driver \
  -f values-custom.yaml \
  --namespace kube-system
```

### Step 3: Install cnfs-nas-daemon Component

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: cnfs-system
spec:
  finalizers:
  - kubernetes
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: cnfs-nas-daemon
  namespace: cnfs-system
---
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: cnfs-nas-daemon
  namespace: cnfs-system
spec:
  revisionHistoryLimit: 10
  selector:
    matchLabels:
      app: cnfs-nas-daemon
  template:
    metadata:
      creationTimestamp: null
      labels:
        app: cnfs-nas-daemon
        app.kubernetes.io/managed-by: Helm
        app.kubernetes.io/version: 0.1.0
        helm.sh/chart: cnfs-nas-daemon-0.1.4
    spec:
      affinity:
        nodeAffinity:
          requiredDuringSchedulingIgnoredDuringExecution:
            nodeSelectorTerms:
              - matchExpressions:
                  - key: type
                    operator: NotIn
                    values:
                      - virtual-kubelet
      containers:
        - args:
            - '--socket=/run/cnfs/alinas-mounter.sock'
            - '--driver=alinas'
          image: >-
            registry-us-west-1-vpc.ack.aliyuncs.com/acs/csi-alinas:v2.0-2a209ad-aliyun # Image address needs to be changed to current cluster region address
          imagePullPolicy: IfNotPresent
          name: mount-proxy
          resources:
            limits:
              cpu: '1'
            requests:
              cpu: 500m
              memory: 1Gi
          securityContext:
            privileged: true
          terminationMessagePath: /dev/termination-log
          terminationMessagePolicy: File
          volumeMounts:
            - mountPath: /dev
              mountPropagation: HostToContainer
              name: host-dev
            - mountPath: /var/lib/kubelet
              mountPropagation: Bidirectional
              name: kubelet-dir
            - mountPath: /run/cnfs
              name: cnfs-dir
            - mountPath: /etc/aliyun/cpfs
              name: etc-dir
              subPath: cpfs
            - mountPath: /etc/aliyun/alinas
              name: etc-dir
              subPath: alinas
            - mountPath: /var/log/aliyun/cpfs
              name: log-dir
              subPath: cpfs
            - mountPath: /var/log/aliyun/alinas
              name: log-dir
              subPath: alinas
            - mountPath: /var/run/alinas
              name: cnfs-dir
              subPath: alinas
            - mountPath: /var/run/cpfs
              name: cnfs-dir
              subPath: cpfs
            - mountPath: /var/run/efc
              name: cnfs-dir
              subPath: efc
            - mountPath: /etc/hosts
              name: hosts
      dnsPolicy: ClusterFirstWithHostNet
      hostIPC: true
      hostNetwork: true
      priorityClassName: system-node-critical
      restartPolicy: Always
      schedulerName: default-scheduler
      securityContext: {}
      serviceAccount: cnfs-nas-daemon
      serviceAccountName: cnfs-nas-daemon
      terminationGracePeriodSeconds: 30
      tolerations:
        - operator: Exists
      volumes:
        - hostPath:
            path: /var/lib/kubelet
            type: ''
          name: kubelet-dir
        - hostPath:
            path: /dev
            type: ''
          name: host-dev
        - hostPath:
            path: /run/cnfs
            type: DirectoryOrCreate
          name: cnfs-dir
        - hostPath:
            path: /etc/cnfs
            type: DirectoryOrCreate
          name: etc-dir
        - hostPath:
            path: /var/log/cnfs
            type: DirectoryOrCreate
          name: log-dir
        - hostPath:
            path: /run/cnfs/alinas.hosts
            type: FileOrCreate
          name: hosts
  updateStrategy:
    type: OnDelete
```

### Step 4: Verify Installation

```bash
# Check CSI driver registration
kubectl get csidriver bmcpfsplugin.csi.alibabacloud.com

# Verify controller deployment
kubectl get deployment -n kube-system -l app=csi-provisioner

# Check node plugin daemonset
kubectl get daemonset -n kube-system -l app=cnfs-nas-daemon

# Check cnfs-nas-daemon node plugin
kubectl get daemonset -n cnfs-system -l app=csi-plugin

# Verify pod status
kubectl get pods -n kube-system | grep csi
```

Expected output should show:
- CSI driver `bmcpfsplugin.csi.alibabacloud.com` registered
- Controller pods running (2 replicas by default)
- Node plugin pods running on all nodes

## Configuration

### StorageClass Configuration

Create a StorageClass to define how BMCPFS volumes should be provisioned:

```yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: bmcpfs-sc
provisioner: bmcpfsplugin.csi.alibabacloud.com
parameters:
  # CPFS file system configuration
  fileSystemId: "cpfs-xxxxxxxxx"
  vscMountTarget: "cpfs-xxxxxxxxx-vsc.cn-hangzhou.cpfs.nas.aliyuncs.com"
  vpcMountTarget: "cpfs-xxxxxxxxx-vpc.cn-hangzhou.cpfs.nas.aliyuncs.com"
  path: "/shared"  # Optional subpath within the file system
reclaimPolicy: Retain
allowVolumeExpansion: false
volumeBindingMode: Immediate
```

### StorageClass Parameters

| Parameter | Description | Required | Example |
|-----------|-------------|----------|---------|
| `fileSystemId` | CPFS file system identifier | Yes | `cpfs-xxxxxxxxx` |
| `vscMountTarget` | VSC network mount target | Yes | `cpfs-xxx-vsc.region.cpfs.nas.aliyuncs.com` |
| `vpcMountTarget` | VPC network mount target | Yes | `cpfs-xxx-vpc.region.cpfs.nas.aliyuncs.com` |
| `path` | Subpath within file system | No | `/data`, `/shared` |

Apply the StorageClass:

```bash
kubectl apply -f storageclass.yaml
```

## Usage

### Static Volume Provisioning

BMCPFS only supports static provisioning. Create a PersistentVolume for your pre-existing CPFS file system:

```yaml
apiVersion: v1
kind: PersistentVolume
metadata:
  name: bmcpfs-static-pv
spec:
  capacity:
    storage: 500Gi
  accessModes:
    - ReadWriteMany
  persistentVolumeReclaimPolicy: Retain
  csi:
    driver: bmcpfsplugin.csi.alibabacloud.com
    volumeHandle: "cpfs-xxxxxxxxx"
    volumeAttributes:
      vscMountTarget: "cpfs-xxxxxxxxx-vsc.cn-hangzhou.cpfs.nas.aliyuncs.com"
      vpcMountTarget: "cpfs-xxxxxxxxx-vpc.cn-hangzhou.cpfs.nas.aliyuncs.com"
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: bmcpfs-static-pvc
  namespace: default
spec:
  accessModes:
    - ReadWriteMany
  resources:
    requests:
      storage: 500Gi
  volumeName: bmcpfs-static-pv
```

### EFC Cache

To use an `EFCCache` managed by the EFC operator, set `efcCacheRef` in the PV's CSI volume attributes (or as a parameter on the StorageClass). Example PV `spec.csi` configuration:

```yaml
csi:
  driver: bmcpfsplugin.csi.alibabacloud.com
  volumeHandle: "<filesystemID>+<unique-suffix>"
  volumeAttributes:
    vscMountTarget: "<filesystemID>-vsc.cn-hangzhou.cpfs.nas.aliyuncs.com"
    vpcMountTarget: "<filesystemID>-vpc.cn-hangzhou.cpfs.nas.aliyuncs.com"
    efcCacheRef: "<namespace>/<cache>/<source>"
```

Replace `<filesystemID>` with the CPFS file system ID matching the mount targets. **Different static PVs must have different `volumeHandle` values**, including PVs using different caches and cached versus direct-access PVs on the same file system. For example, use `cpfs-xxxxxxxxx+cache-a`, `cpfs-xxxxxxxxx+cache-b`, and `cpfs-xxxxxxxxx+direct`. Different cache options or `bindtag` values do not prevent kubelet from merging volumes with the same handle.

On VSC nodes, `SKIP_BMCPFS_DETACH` defaults to `false`: controller unpublish rejects handles with a non-empty `+suffix`, retaining the VolumeAttachment (VA) and shared cloud attach. Plain handles keep the existing detach behavior, so mixing plain and suffixed handles is not guaranteed to be safe. For shared scenarios, set `SKIP_BMCPFS_DETACH=true` globally in the BMCPFS controller: `ControllerUnpublishVolume` returns success without cloud detach, allowing the VA to be removed while the cloud attach remains. Reclamation requires VSC/node lifecycle management or manual cleanup after confirming there are no remaining users; the final volume does not automatically detach. The implementation does not coordinate automatic detach across handles. See [Unmount and shared attach](bmcpfs-access-point.md#unmount-and-shared-attach).

All three components must be DNS labels. The referenced cache source must use `cpfs-vpc://` or `cpfs-pov://`, and the filesystem ID in its mount target host must equal the volume's filesystem ID (the `volumeHandle` before any `+` suffix). The mount target, network type and subpath may differ, so a VSC volume can use a cache that mounts over VPC and a `mountpointAutoSwitch` fallback keeps the cache. Cross-mount-target handshakes require an EFC build that identifies CPFS peers by filesystem ID; older builds still read correct data but lose the verified rootlist and GetNodeList. The node driver reads the `EFCCache` lazily; volumes without `efcCacheRef` do not require the EFC CRD. Installing the RBAC rule while the CRD is absent is harmless. Cache mount options and `bindtag` are driver-managed and must not be supplied in `mountOptions` when this attribute is set. Because every referenced source is CPFS, the driver also sets `g_cpfs_SizeTrusted=true`.

The EFC service domain is `<service>.<namespace>.svc`, without a trailing dot. Resolution relies on the cluster search domains in the alinas mount-proxy's `/etc/resolv.conf`, so custom Kubernetes cluster domains are supported without hard-coding `cluster.local`. The `cnfs-nas-daemon` mount-proxy uses `hostNetwork: true` and must set `dnsPolicy: ClusterFirstWithHostNet`, as shown above, to use cluster DNS and its search domains.

Cache discovery uses the Service DNS result as seeds and asks a handshake-verified Cache root for its node list. The driver sets both `g_tier_DadiRootClientType=2` and `g_distributed_RootClientType=2`, enables `g_distributed_ReliableRootlistEnable`, `g_distributed_NodeListFromCacheEnable`, and `g_tier_DadiUseHashRingRootlist`, and keeps `g_tier_DadiDomainName`/`g_tier_DadiDomainPort`. CSI does not watch ConfigMaps or EndpointSlices; the Cache operator publishes membership to the Cache Pods. Generated cache options participate in `bindtag` so new discovery settings do not reuse an old DNS-only bindroot. Network policies must allow the EFC handshake/GetNodeList TCP RPC port as well as the configured cache data transport; the RPC port defaults to `rootPort + 1` (17981 for the first source).

The current EFC source defaults `distributed_DomainRootlistRefreshIntervalSec` to 60 seconds, `distributed_NodeListFetchAttempts` to 3, and `distributed_GetNodeListTimeoutMs` to 1000. Peers are selected randomly from existing handshake-ready connections; the first successful nonempty reply is merged with DNS seeds. A failed or empty reply falls back to the current DNS seeds, not a guarantee that the previous full list is retained. The root returns its locally known ring, not an API-server snapshot; scale-down convergence and DNS/RPC load need testing per EFC instance, not per CSI Pod. `g_distributed_DomainRootlistRefreshIntervalSec` can be supplied in `mountOptions` for tuning; lowering it increases both discovery traffic and refresh frequency.

Upgrade the EFC package in the **alinas mount-proxy** as well as the Cache image before using these flags. Updating only the CSI plugin or Cache Pod cannot upgrade already mounted client processes. The default RPM versions in `VERSIONS` and `build/mount-proxy/Dockerfile` predate this feature and need a published, GetNodeList-capable replacement for the target architecture; do not deploy the old `ali-csi-alinas-ef4310b` image with the new options. Recreate PV/PVC mounts with the new client image to apply the changed bindroot configuration. This discovery change does not perform CPFS-to-VSC attachment or change backend VPC/VSC selection.

### Using BMCPFS in Pods

Deploy a pod that uses the BMCPFS volume:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: bmcpfs-test-pod
  namespace: default
spec:
  containers:
    - name: app
      image: nginx:latest
      volumeMounts:
        - name: bmcpfs-volume
          mountPath: /data
          mountPropagation: Bidirectional
      command:
        - "/bin/sh"
        - "-c"
        - "echo 'Hello BMCPFS' > /data/test.txt && tail -f /data/test.txt"
  volumes:
    - name: bmcpfs-volume
      persistentVolumeClaim:
        claimName: bmcpfs-static-pvc
  nodeSelector:
    # Target Lingjun nodes for optimal performance (if available)
    node-type: lingjun
```

### Multi-Pod Shared Access

BMCPFS supports ReadWriteMany access mode, enabling multiple pods to simultaneously access the same volume:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: bmcpfs-shared-app
spec:
  replicas: 3
  selector:
    matchLabels:
      app: shared-app
  template:
    metadata:
      labels:
        app: shared-app
    spec:
      containers:
        - name: app
          image: nginx:latest
          volumeMounts:
            - name: shared-storage
              mountPath: /shared
      volumes:
        - name: shared-storage
          persistentVolumeClaim:
            claimName: bmcpfs-static-pvc
```

### Network Type Detection

The BMCPFS driver automatically selects the optimal network type:

### Lingjun Nodes (Bare Metal)
- **Network Type**: VSC
- **Performance**: High-throughput, low-latency direct access
- **Node ID Pattern**: Starts with `lingjun:`

### Standard Nodes (ECS)
- **Network Type**: VPC
- **Compatibility**: Standard cloud infrastructure
- **Node ID Pattern**: Starts with `common:`

## Upgrade

```
# Backup current values
helm get values bmcpfs-csi-driver -n kube-system > backup-values.yaml

# Upgrade to new version
helm upgrade bmcpfs-csi-driver \
  ./deploy/charts/alibaba-cloud-csi-driver \
  -f backup-values.yaml \
  --namespace kube-system

# Verify upgrade
kubectl rollout status deployment/csi-provisioner -n kube-system
kubectl rollout status daemonset/csi-plugin -n kube-system
```

## Uninstall

```shell
# First delete all PVCs
kubectl delete pvc --all -A

# Uninstall Helm release
helm uninstall bmcpfs-csi-driver -n kube-system

# Uninstall cnfs-nas-daemon component
kubectl delete daemonset cnfs-nas-daemon -n cnfs-system

# Clean up CSI driver registration
kubectl delete csidriver bmcpfsplugin.csi.alibabacloud.com

# Verify cleanup
kubectl get pods -n kube-system | grep csi
```

## Coexistence

BMCPFS can coexist with other CSI drivers:

```yaml
csi:
  bmcpfs:
    enabled: true
  nas:
    enabled: true  # Keep NAS for compatibility
  disk:
    enabled: true  # Keep disk for block storage
```

## Support and Community

- **Issues**: Report issues at [GitHub Issues](https://github.com/kubernetes-sigs/alibaba-cloud-csi-driver/issues)
- **Documentation**: Refer to main [project documentation](../README.md)
- **Community**: Join DingDing Group (ID: 33936810) for discussions

## Security

Report security vulnerabilities to kubernetes-security@service.aliyun.com

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](../LICENSE) file for details.