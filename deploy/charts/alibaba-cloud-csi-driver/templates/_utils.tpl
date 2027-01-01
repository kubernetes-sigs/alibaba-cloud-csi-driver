{{- define "registry" -}}
{{- $vpc := (eq .deploy.network "vpc") -}}
{{- if (eq .deploy.network nil) -}}
    {{- $vpc = .deploy.ecs -}}
{{- end -}}
{{- if $vpc -}}
    {{- if (ne .images.registryVPC nil) -}}
        {{- .images.registryVPC -}}
    {{- else if (eq .deploy.regionID nil) -}}
        registry-cn-hangzhou.ack.aliyuncs.com
    {{- else -}}
        registry-{{ .deploy.regionID }}-vpc.ack.aliyuncs.com
    {{- end -}}
{{- else -}}
    {{- if (ne .images.registry nil) -}}
        {{- .images.registry -}}
    {{- else if (eq .deploy.regionID nil) -}}
        registry-cn-hangzhou.ack.aliyuncs.com
    {{- else -}}
        registry-{{ .deploy.regionID }}.ack.aliyuncs.com
    {{- end -}}
{{- end -}}
{{- end -}}


{{- define "imageSpec" -}}
{{- $v := index . 0 -}}
{{- $container := index . 1 -}}
{{- $cv := get $v.images $container -}}
{{ printf "%s/%s:%s" (include "registry" $v) $cv.repo $cv.tag | quote }}
{{- end -}}

{{- define "enabledPlugins" -}}
    {{- $drivers := list -}}
    {{- $csi := . -}}
    {{- range $key := tuple "disk" "nas" "oss" "bmcpfs" "ens" }}
        {{- if (index $csi $key).enabled -}}
            {{- $drivers = append $drivers $key -}}
        {{- end -}}
    {{- end -}}
    {{- $drivers | join "," -}}
{{- end -}}

{{- define "enabledControllers" -}}
    {{- $drivers := list -}}
    {{- $csi := . -}}
    {{- range $key := tuple "disk" "nas" "oss" "bmcpfs" "ens" }}
        {{- $val := index $csi $key -}}
        {{- if and $val.enabled $val.controller.enabled -}}
            {{- $drivers = append $drivers $key -}}
        {{- end -}}
    {{- end -}}
    {{- $drivers | join "," -}}
{{- end -}}

{{- define "akEnv" -}}
{{- if .enabled -}}
- name: ACCESS_KEY_ID
  valueFrom:
    secretKeyRef:
      name: {{ .secretName }}
      key: {{ default "id" .idKey }}
- name: ACCESS_KEY_SECRET
  valueFrom:
    secretKeyRef:
      name: {{ .secretName }}
      key: {{ default "secret" .secretKey }}
{{- end -}}
{{- end -}}

{{- define "kubeletDirEnv" -}}
{{- $d := clean . -}}
{{- if ne $d "/var/lib/kubelet" -}}
- name: KUBELET_ROOT_DIR
  value: {{ $d | quote }}
{{- end -}}
{{- end -}}

{{- /* One combined csi-sidecars (AIO) container per driver. The controllers
match the standalone sidecar set; oss has no resizer because its controller
socket serves no Node service. */ -}}
{{- define "aioSidecar" -}}
{{- $root := .root -}}
{{- $driver := .driver -}}
{{- $controllers := list "provisioner" -}}
{{- if ne $driver "oss" -}}
{{- $controllers = append $controllers "resizer" -}}
{{- end -}}
{{- if has $driver (list "disk" "oss" "bmcpfs") -}}
{{- $controllers = prepend $controllers "attacher" -}}
{{- end -}}
{{- if eq $driver "disk" -}}
{{- $controllers = append $controllers "snapshotter" -}}
{{- end -}}
{{- $fstype := "ext4" -}}
{{- if eq $driver "nas" }}{{ $fstype = "nfs" }}{{ else if eq $driver "oss" }}{{ $fstype = "ossfs" }}{{ else if eq $driver "bmcpfs" }}{{ $fstype = "bmcpfs" }}{{ end -}}
{{- $workers := 32 -}}
{{- if eq $driver "disk" }}{{ $workers = 1200 }}{{ else if eq $driver "bmcpfs" }}{{ $workers = 256 }}{{ end -}}
- name: csi-sidecars-{{ $driver }}
  image: {{ include "imageSpec" (list $root.Values "csiSidecars") }}
  args:
    - --csi-address=/csi/csi.sock
    - --controllers={{ $controllers | join "," }}
    - --http-endpoint=:{{ .port }}
    - --leader-election=true
    - --v=5
    - --logging-format={{ $root.Values.logging.format }}
    - --kube-api-qps=1000
    - --kube-api-burst=2000
    - --attacher-worker-threads={{ $workers }}
    - --attacher-timeout=150s
    - --retry-interval-start=500ms
    - --provisioner-volume-name-prefix={{ $driver }}
    - --provisioner-default-fstype={{ $fstype }}
    - --provisioner-extra-create-metadata=true
    - --resizer-handle-volume-inuse-error=false
{{- if eq $driver "disk" }}
    - --provisioner-strict-topology=true
    - --resizer-extra-modify-metadata
{{- /* Disk defaults to off. An explicit driver gate takes precedence over AllAlpha. */}}
{{- $gates := dict "AllAlpha" "false" }}
{{- range splitList "," ($root.Values.deploy.featureGates | default "") }}
  {{- $kv := splitn "=" 2 . }}
  {{- if eq (len $kv) 2 }}
    {{- $_ := set $gates (trim $kv._0) (trim $kv._1) }}
  {{- end }}
{{- end }}
    - --feature-gates=CSIVolumeGroupSnapshot={{ $gates.EnableVolumeGroupSnapshots | default $gates.AllAlpha }}
    - --snapshotter-snapshot-name-prefix=alibabacloud-disk
    - --snapshotter-groupsnapshot-name-prefix=alibabacloud-disk
    - --snapshotter-extra-create-metadata=true
{{- end }}
  resources:
    requests:
      cpu: 10m
      memory: 16Mi
    limits:
      cpu: "1"
      memory: 2Gi
  ports:
    - containerPort: {{ .port }}
      name: {{ $driver }}-aio-http
      protocol: TCP
  # No HTTP probes: the process binds its HTTP port only after acquiring the
  # lease, so probes on standby replicas would fail forever.
  securityContext:
    allowPrivilegeEscalation: false
    readOnlyRootFilesystem: true
  volumeMounts:
    - name: {{ $driver }}-provisioner-dir
      mountPath: /csi
{{- end -}}

{{- define "nasNeedsOidcProxyCA" -}}
{{- $needs := false -}}
{{- range .tokenRequests -}}
{{- if ne .audience "sts.aliyuncs.com" -}}
{{- $needs = true -}}
{{- end -}}
{{- end -}}
{{- if $needs }}true{{- end -}}
{{- end -}}

{{- define "networkEnv" -}}
{{- if (ne .network nil) -}}
- name: ALIBABA_CLOUD_NETWORK_TYPE
  value: {{ .network | quote }}
{{- else if .ecs -}}
- name: ALIBABA_CLOUD_NETWORK_TYPE
  value: "vpc"
{{- end -}}
{{- end -}}
