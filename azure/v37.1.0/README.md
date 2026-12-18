# :zap: Giant Swarm Release v37.1.0 for Azure :zap:

## Changes compared to v37.0.0

### Components

- cluster-azure from v10.7.0 to v10.7.1
- Flatcar from v4757.2.4 to [v4757.2.5](https://www.flatcar.org/releases/#release-4757.2.5)
- Kubernetes from v1.37.3 to [v1.37.4](https://github.com/kubernetes/kubernetes/blob/master/CHANGELOG/CHANGELOG-1.37.md#v1.37.4)
- os-tooling from v1.40.0 to v1.42.0

### cluster-azure [v10.7.0...v10.7.1](https://github.com/giantswarm/cluster-azure/compare/v10.7.0...v10.7.1)

#### Changed

- Chart: Pull the `cluster` dependency from `oci://gsoci.azurecr.io/charts/giantswarm` instead of the HTTP `cluster-catalog`.
- Reference control plane data disks by `/dev/disk/azure/data/by-lun/<lun>` instead of `/dev/disk/azure/scsi1/lun<lun>`, so that control plane nodes also find their etcd, containerd, and kubelet disks on VM sizes with an NVMe disk controller, such as the v6 sizes.

#### Removed

- Remove the unused `internal.teleport.version` value. No template read it.

#### Fixed

- Retry failed upgrades of the Azure `HelmRelease` objects indefinitely, consistent with other `cluster*` charts, so that one failed upgrade no longer leaves them stalled.

### Apps

- azuredisk-csi-driver from v2.3.0 to v2.3.1
- azurefile-csi-driver from v2.1.1 to v2.1.2
- cilium-servicemonitors from v0.2.0 to v0.3.0
- metrics-server from v2.8.1 to v2.8.2
- node-exporter from v1.21.2 to v1.22.0
- observability-bundle from v3.9.0 to v3.10.0
- prometheus-blackbox-exporter from v0.12.0 to v0.13.0
- security-bundle from v2.6.0 to v2.7.0

### azuredisk-csi-driver [v2.3.0...v2.3.1](https://github.com/giantswarm/azuredisk-csi-driver-app/compare/v2.3.0...v2.3.1)

#### Fixed

- Grant the controller's `csi-provisioner` permission to watch and update `volumesnapshots`, and its `csi-provisioner` and `csi-resizer` permission to read `volumeattributesclasses`, as the current sidecar versions require.

### azurefile-csi-driver [v2.1.1...v2.1.2](https://github.com/giantswarm/azurefile-csi-driver-app/compare/v2.1.1...v2.1.2)

#### Fixed

- Grant the controller's `csi-provisioner` permission to watch and update `volumesnapshots`, and its `csi-resizer` permission to read `volumeattributesclasses`, as the current sidecar versions require.

### cilium-servicemonitors [v0.2.0...v0.3.0](https://github.com/giantswarm/cilium-servicemonitors-app/compare/v0.2.0...v0.3.0)

#### Added

- Optionally scrape the Hubble flow metrics of the Cilium agents (`hubbleMetrics.enabled`, off by default).
- Declare the `io.giantswarm.application.managed` (`true`) annotation, the last field this

#### Fixed

- Relabeling settings are lists validated against the relabel config, and `releaseLabel` is declared.
- Set the team label from the chart annotation.
- Align the chart `appVersion` with the chart version.
- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.

### metrics-server [v2.8.1...v2.8.2](https://github.com/giantswarm/metrics-server-app/compare/v2.8.1...v2.8.2)

#### Fixed

- Allow metrics-server to reach the kubelet port of private IP addresses in its CiliumNetworkPolicy. While a node joins or leaves the cluster, Cilium does not count its IP address as part of the cluster, so the scrapes of that node were denied and counted as network policy drops.

### node-exporter [v1.21.2...v1.22.0](https://github.com/giantswarm/node-exporter-app/compare/v1.21.2...v1.22.0)

#### Changed

- Stop collecting per-node series nobody reads: pod network interfaces in the network and ethtool collectors, ethtool stats other than the AWS ENA allowance counters, systemd units and sockets other than the units alerts and runbooks check, `node_filesystem_readonly`, `node_filesystem_device_error`, `node_scrape_collector_duration_seconds` and the XFS collector (giantswarm/giantswarm#38930).
- Render the network policy only when the exporter runs on the pod network, and allow metrics scraping only from the monitoring agent.

### observability-bundle [v3.9.0...v3.10.0](https://github.com/giantswarm/observability-bundle/compare/v3.9.0...v3.10.0)

#### Added

- Add the `bundle.giantswarm.io/member-chart` label with the chart name to each member `OCIRepository`, so a member can be found by label.

#### Changed

- Update `kube-prometheus-stack` to 25.0.1 (chart 93.5.0, Prometheus Operator v0.95.2).

#### Fixed

- Collect kubelet, API server, controller manager and scheduler metrics when `kube-prometheus-stack` runs outside `kube-system`.
- KSM custom resource state: Pin Flux resources to explicit API versions (`v1`, `v2` for `HelmRelease`, `v1beta3` for `Alert` and `Provider`) instead of `"*"`, which made kube-state-metrics watch every served version and emit duplicate series. `OCIRepository` moves from `v1beta2`, which Flux 2.8 removes, to `v1`. `ImagePolicy`, `ImageRepository` and `ImageUpdateAutomation` now use `image.toolkit.fluxcd.io/v1`, which needs Flux 2.7 or newer.
- KSM custom resource state: Read the Flux `HelmRelease` `revision` label from `status.history[0].chartVersion`, as `status.lastAppliedRevision` no longer exists in the `v2` API and the label was always empty.

### prometheus-blackbox-exporter [v0.12.0...v0.13.0](https://github.com/giantswarm/prometheus-blackbox-exporter-app/compare/v0.12.0...v0.13.0)

#### Changed

- The `http_2xx_egress` module sends HEAD requests instead of GET. The internet egress probes of github.com, grafana.com and www.giantswarm.io downloaded 540 KB, 1.7 MB and 116 KB on every probe, from every node every 30s, about 6.8 GB per node per day, which is billed per GB where nodes sit behind a NAT gateway (for example on AWS). A HEAD request still checks DNS, TCP, TLS and the HTTP status, and downloads no body, but it no longer catches a path that completes the handshake and stalls on a large response. A probe that runs out of time no longer ends with `probe_http_status_code` 200 and `probe_success` 0, it reports 0 for the status code. Installations that set `method` for `http_2xx_egress` in their custom values keep it; a copy without `method` now sends HEAD too, and a copy with a different name, such as a proxy variant, is not changed.

### security-bundle [v2.6.0...v2.7.0](https://github.com/giantswarm/security-bundle/compare/v2.6.0...v2.7.0)

#### Changed

- Update `kyverno-policies` (app) to v0.29.0.
- Update `starboard-exporter` (app) to v1.3.6.
