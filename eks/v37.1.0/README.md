# :zap: Giant Swarm Release v37.1.0 for EKS :zap:

## Changes compared to v37.0.0

### Components

- cluster-eks from v4.2.1 to v4.4.0
- Flatcar from v4757.2.4 to [v4757.2.5](https://www.flatcar.org/releases/#release-4757.2.5)
- Kubernetes from v1.37.3 to [v1.37.4](https://github.com/kubernetes/kubernetes/blob/master/CHANGELOG/CHANGELOG-1.37.md#v1.37.4)
- os-tooling from v1.40.0 to v1.42.0

### cluster-eks [v4.2.1...v4.4.0](https://github.com/giantswarm/cluster-eks/compare/v4.2.1...v4.4.0)

#### Changed

- Chart: Pull the `cluster` dependency from `oci://gsoci.azurecr.io/charts/giantswarm` instead of the HTTP `cluster-catalog`.
- Karpenter: Render the kubelet reservations and eviction threshold on the `KarpenterMachinePool`, with the values aws-resolver-rules-operator hardcodes today, so the `EC2NodeClass` keeps them once the operator takes the kubelet configuration from the `KarpenterMachinePool`.
- Breaking change: Replace the single OIDC identity provider of `global.controlPlane.oidc` with up to 10 providers in `global.controlPlane.oidc.eks.issuers`, keyed by the identity provider config name, and render them into `oidcIdentityProviderConfigs`. This requires a CAPA version that supports `oidcIdentityProviderConfigs`. The schema now rejects the previous fields below `global.controlPlane.oidc`.

### Apps

- cilium-servicemonitors from v0.2.0 to v0.3.0
- metrics-server from v2.8.1 to v2.8.2
- security-bundle from v2.6.0 to v2.7.0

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

### security-bundle [v2.6.0...v2.7.0](https://github.com/giantswarm/security-bundle/compare/v2.6.0...v2.7.0)

#### Changed

- Update `kyverno-policies` (app) to v0.29.0.
- Update `starboard-exporter` (app) to v1.3.6.
