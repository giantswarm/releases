# :zap: Giant Swarm Release v38.0.0 for CAPA :zap:

## Changes compared to v37.1.0

### Components

- cluster-aws from v11.6.0 to v11.6.1
- Flatcar from v4757.2.5 to [v4757.2.6](https://www.flatcar.org/releases/#release-4757.2.6)
- Kubernetes from v1.37.4 to [v1.38.0](https://github.com/kubernetes/kubernetes/blob/master/CHANGELOG/CHANGELOG-1.38.md#v1.38.0)
- os-tooling from v1.42.0 to v1.42.1

### cluster-aws [v11.6.0...v11.6.1](https://github.com/giantswarm/cluster-aws/compare/v11.6.0...v11.6.1)

#### Changed

- Chart: Pull the `cluster` dependency from `oci://gsoci.azurecr.io/charts/giantswarm` instead of the HTTP `cluster-catalog`.

#### Fixed

- Karpenter: Estimate a node's `ephemeral-storage` from the volume that holds the kubelet root dir. Node pools mark the `/var/lib` volume (`/dev/xvdd`) as `rootVolume` instead of the OS volume, and node pools with `kubeletVolume: instanceStore` set `instanceStorePolicy: RAID0`. Before, Karpenter did not launch nodes for pods requesting more than about 12.5Gi of `ephemeral-storage` (with the default `rootVolumeSizeGB`). This replaces existing Karpenter nodes, even without an OS image change, as their `EC2NodeClass` drifts.

### Apps

- node-exporter from v1.21.2 to v1.22.0
- observability-bundle from v3.9.0 to v3.10.0
- prometheus-blackbox-exporter from v0.12.0 to v0.13.0
- teleport-kube-agent from v0.13.0 to v0.13.1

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

### teleport-kube-agent [v0.13.0...v0.13.1](https://github.com/giantswarm/teleport-kube-agent-app/compare/v0.13.0...v0.13.1)

#### Changed

- Replaced the allow-all network policy with a least-privilege `CiliumNetworkPolicy`, keeping a narrowed `NetworkPolicy` as fallback when Cilium policies are disabled. Agents serving applications or databases can reach them anywhere in the cluster.
- Updated `teleport-kube-agent` to upstream version `v18.11.18`.
