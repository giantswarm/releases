# :zap: Giant Swarm Release v37.2.0 for EKS :zap:

## Changes compared to v37.1.0

### Components

- cluster-eks from v4.4.0 to v4.5.0
- cluster from v9.6.0 to v9.7.0
- Flatcar from v4757.2.5 to [v4757.2.6](https://www.flatcar.org/releases/#release-4757.2.6)

### cluster-eks [v4.4.0...v4.5.0](https://github.com/giantswarm/cluster-eks/compare/v4.4.0...v4.5.0)

#### Added

- Add `global.nodePools.<name>.maxPods` for Karpenter node pools, rendered into the `EC2NodeClass` kubelet configuration. Defaults to 110, the same as on CAPA clusters, and allows 1 to 250. Needs aws-resolver-rules-operator with giantswarm/aws-resolver-rules-operator#544 on the management cluster. The `EC2NodeClass` changes once, so Karpenter replaces the existing nodes as drifted.
- Enable `cilium-extensions` with the Cilium IP pre-allocation per node size (`cluster.providerIntegration.apps.ciliumExtensions.enable`, values in `global.apps.ciliumExtensions`). Karpenter waits for it, so new nodes start with their `CiliumNodeConfig`, but only when the cluster's Release contains `cilium-extensions` and the app is rendered.
- Add `global.controlPlane.authenticationMode` and `global.controlPlane.accessEntries` for EKS access entries. See [docs/access-entries.md](docs/access-entries.md).

#### Changed

- Grant cluster access through EKS access entries. The default `authenticationMode` is `API_AND_CONFIG_MAP`, so upgrading switches existing clusters from `CONFIG_MAP`, which can't be undone. The role of the `AWSClusterRoleIdentity`, which CAPA, CAPI and Flux use, and `GiantSwarmAdmin` get the `AmazonEKSClusterAdminPolicy` and the group `giantswarm:cluster-admins`. A ClusterResourceSet binds that group to `cluster-admin` in the workload cluster, so Kyverno accepts the policies with generate rules that Flux installs. New clusters get no access entry of their own for the cluster creator. The Karpenter node role gets an `EC2_LINUX` entry. `aws-auth` keeps the same mappings until the mode is `API`. Set `global.controlPlane.authenticationMode` to `CONFIG_MAP` to keep a cluster on `aws-auth` only.
- Deprecate `global.controlPlane.roleMapping` in favour of `global.controlPlane.accessEntries`. It still goes to `aws-auth`, and rendering fails if it is set with `authenticationMode` `API`.
- Cilium: Enable ENI prefix delegation (`eni.awsEnablePrefixDelegation`). Without it, xlarge and 2xlarge nodes can only run 42 pods. It only applies to nodes that join after the `cilium-operator` restarted with the new flag.

### cluster [v9.6.0...v9.7.0](https://github.com/giantswarm/cluster/compare/v9.6.0...v9.7.0)

#### Added

- Apps: Add `cilium-extensions` HelmRelease, installed after `cilium`. It holds resources that need Cilium's CRDs, such as the CiliumNodeConfigs for ENI IP pre-allocation per node size. Disabled by default.
- Apps: Add `security-profiles-operator` v0.1.1.
- Control Plane: Add a `policies.kyverno.io/v1` PolicyException next to each `kyverno.io/v2` one for Kamaji control planes, so the exceptions also apply to the CEL (ValidatingPolicy) versions of the policies. The CEL ones are always rendered with Kamaji; set `global.kyvernoPolicyExceptions.legacy.enabled: false` to stop rendering the legacy ones, or `global.kyvernoPolicyExceptions.enabled: false` to render none.
- Control Plane: Label the Kamaji `kyverno.io/v2` PolicyExceptions with `policy.giantswarm.io/migrated-to-cel: "true"`, to mark them as migrated to CEL.

#### Changed

- Control Plane: Move the Kamaji PolicyExceptions from the `policy-exceptions` namespace to `kube-system`.
- Control Plane: Enable API server aggregator routing by default, so webhooks and aggregated APIs are reached directly at endpoint IPs. This rolls the control plane nodes.
- Cilium: Discover the API server endpoints and fail over between them by default, so agents do not depend on the API load balancer. Only applies with cilium-app v1.7.0 or later, and providers can turn it off.

#### Removed

- Teleport: Remove the unused `providerIntegration.teleport.version` value. No template read it.

#### Fixed

- Apps: Quote `clusterName` in the cluster-probes values, so a cluster name YAML reads as another type, such as one made only of digits, still reaches the chart as a string. The cluster-probes values schema requires a string.
- Control Plane: Remove the duplicate `app.kubernetes.io/managed-by` label from the Kamaji PolicyExceptions. The hardcoded `kyverno-policy-operator` value was overridden by `Helm` anyway.
- Control Plane: The Kamaji etcd PolicyException now matches the etcd Pods and Jobs. A stray `"` at the end of its name pattern meant it matched nothing.
- Apps: Quote the cluster name in the values of cert-manager-crossplane-resources, cluster-autoscaler, cluster-autoscaler-crossplane-resources, external-dns, external-dns-crossplane-resources, kamaji-etcd, observability-bundle and security-bundle. A cluster name YAML reads as another type, such as one made only of digits, now reaches these charts as a string, which their values schemas require.
- SELinux: Node bootstrap no longer fails when a file is removed while `restorecon` relabels the node. `restorecon` now ignores removed files.
- Apps: Pass `apiServerPort` to cluster-probes as an integer, not a quoted string. The cluster-probes values schema requires an integer, so its HelmRelease failed to install.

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
