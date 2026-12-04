# :zap: Giant Swarm Release v37.0.0 for AKS :zap:

## Changes compared to v36.3.0

### Components

- cluster-aks from v0.13.0 to v1.0.0
- Kubernetes from v1.36.5 to [v1.37.1](https://github.com/kubernetes/kubernetes/blob/master/CHANGELOG/CHANGELOG-1.37.md#v1.37.1)

### cluster-aks [v0.13.0...v1.0.0](https://github.com/giantswarm/cluster-aks/compare/v0.13.0...v1.0.0)

#### Added

- Add `global.controlPlane.aadProfile.enableAzureRBAC`. When `true`, the chart grants the management cluster's CAPZ identity the Azure Kubernetes Service RBAC Cluster Admin role on the cluster's resource group with a Crossplane `RoleAssignment`, reading the identity's object ID from the Crossplane `UserAssignedIdentity` `capz` on the management cluster.

#### Changed

- **Breaking:** New clusters run with AKS local accounts disabled and Entra ID with Azure RBAC: `global.controlPlane.disableLocalAccounts`, `global.controlPlane.aadProfile.managed` and `global.controlPlane.aadProfile.enableAzureRBAC` now default to `true`. The chart grants the management cluster's CAPZ identity access, so no manual Azure step is needed. Existing clusters would be moved to Entra ID on upgrade, which can't be undone. To keep an existing cluster as it is, set all three to `false` before upgrading; it then renders exactly as before. No group or role assignment for people is created by default: set `aadProfile.adminGroupObjectIDs` or assign an AKS RBAC role. See [docs/entra-id-authentication.md](https://github.com/giantswarm/cluster-aks/blob/main/docs/entra-id-authentication.md).
- Chart: Pull the `cluster` dependency from `oci://gsoci.azurecr.io/charts/giantswarm` instead of the HTTP `cluster-catalog`.
- Render `aadProfile` only when `aadProfile.managed` is `true`. A cluster that explicitly set `managed: false` no longer gets an `aadProfile` block, as AKS can't turn off Entra ID integration anyway.
- Cilium: Turn off API server URL discovery on BYO CNI clusters, as it only finds the `kubernetes` Service ClusterIP without kube-proxy replacement.

#### Fixed

- Network policies: allow DNS to AKS LocalDNS on the node, which Kubernetes 1.37 clusters resolve through. Needs network-policies 0.6.1.

### Apps

- cert-exporter from v2.14.0 to v2.14.2
- cilium from v1.8.1 to v1.9.1
- external-dns from v3.7.2 to v3.8.0
- k8s-dns-node-cache from v2.11.3 to v2.12.0
- net-exporter from v1.25.1 to v1.26.1
- network-policies from v0.6.0 to v0.6.1
- node-exporter from v1.21.1 to v1.21.2
- observability-bundle from v3.8.1 to v3.9.0
- prometheus-blackbox-exporter from v0.11.0 to v0.12.0
- security-bundle from v2.5.0 to v2.6.0

### cert-exporter [v2.14.0...v2.14.2](https://github.com/giantswarm/cert-exporter/compare/v2.14.0...v2.14.2)

#### Added

- Add a `policies.kyverno.io/v1` PolicyException next to the `kyverno.io/v2` one, so the exception also applies to the CEL (ValidatingPolicy) versions of the policies. The CEL one is always rendered; set `kyvernoPolicyExceptions.legacy.enabled: false` to stop rendering the legacy one.
- Label the `kyverno.io/v2` PolicyException with `policy.giantswarm.io/migrated-to-cel: "true"`, to mark it as migrated to CEL.

#### Fixed

- Only render the `policies.kyverno.io/v1` PolicyException when the cluster serves that API, so the chart installs on clusters without the CEL PolicyException CRD.

### cilium [v1.8.1...v1.9.1](https://github.com/giantswarm/cilium-app/compare/v1.8.1...v1.9.1)

#### Changed

- Narrow the Hubble Relay, Hubble UI and certificate generation network policies to the flows each component needs.
- The sync normalizes whitespace, final newlines and script modes in the patched chart, so it passes the generic pre-commit hooks.
- E2E tests only: bump `helm.sh/helm/v3` to `v3.22.1` and `golang.org/x/crypto` to `v0.59.0`. Helm `v3.22.1` uses `ProtonMail/go-crypto`, so the test module no longer imports `golang.org/x/crypto/openpgp` ([GO-2026-5932](https://pkg.go.dev/vuln/GO-2026-5932)).

#### Fixed

- Allow DNS egress in the Hubble Relay, Hubble UI and certificate generation network policies, needed where the API server is reached by a DNS name before other policies are installed.

### external-dns [v3.7.2...v3.8.0](https://github.com/giantswarm/external-dns-app/compare/v3.7.2...v3.8.0)

#### Added

- `serviceTypeFilter` value, rendered as `--service-type-filter`. Set it instead of passing the flag through `extraArgs`, so the RBAC follows it.

#### Changed

- Replace the allow-all egress NetworkPolicy with least-privilege rules. `ciliumNetworkPolicy.enabled`, which had no effect, now renders a CiliumNetworkPolicy instead of the NetworkPolicy, with rules overridable through `ciliumNetworkPolicy.egress` and `ciliumNetworkPolicy.ingress`.
- Limit metrics ingress to `alloy-metrics`.
- Update upstream chart to v1.24.0 (external-dns v0.24.0):
  - Add `fqdnTemplates`, `eventsEmit` and `hostUsers` values.
  - Default the webhook container to a restricted security context.
  - Validate `DNSEndpoint` and `DNSRecord` CRDs at admission. Existing objects that fail validation can no longer be updated until fixed.
  - `gateway-httproute`: a hostname from an annotation or FQDN template now suppresses the listener hostname fallback, so with `policy: sync` records previously created from the listener get deleted.
  - `gateway-tcproute` requires Gateway API CRDs v1.6.0 or newer.
- Render no network policy when `hostNetwork` is enabled.
- **Breaking**: Install CRDs from the `giantswarm/external-dns-crds` image with a pre-install and pre-upgrade hook Job instead of the `kubectl-apply-job` subchart. The `kubectlApplyJob` values are removed and have to be dropped from user values.

#### Fixed

- Grant cluster-scoped read access to Gateway API `listenersets` when `enableGatewayListenerSets` is set together with `namespaced`. ExternalDNS always watches ListenerSets cluster-wide, so the namespaced `Role` was not enough and ExternalDNS failed to sync.
- Grant cluster-scoped read access to `namespaces` when `namespaced` and `gatewayNamespace` are set with a Gateway source. ExternalDNS lists Namespaces cluster-wide for Gateway sources even with `--gateway-namespace`, so without the `ClusterRole` it failed to sync.
- Grant cluster-scoped read access to Gateway API `gateways` when `namespaced` is set with a Gateway source and no `gatewayNamespace`. ExternalDNS lists Gateways in `--gateway-namespace` and ignores `--namespace`, so without `gatewayNamespace` it lists them cluster-wide and the namespaced `Role` was not enough.
- Grant cluster-scoped `list`/`watch` on `nodes` when `namespaced` is set with the `node`, `pod` or `service` source. ExternalDNS lists Nodes cluster-wide for these sources, so without the `ClusterRole` it failed to sync. For `service` this only applies when the new `serviceTypeFilter` value is empty or includes `NodePort`.
- Name the cluster-scoped `ClusterRole`s and `ClusterRoleBinding`s of a namespaced install after the release namespace as well (`<fullname>-<namespace>-<suffix>`), so namespaced releases with the same name in different namespaces no longer conflict. The existing `<fullname>-namespaces` objects are replaced on upgrade.

### k8s-dns-node-cache [v2.11.3...v2.12.0](https://github.com/giantswarm/k8s-dns-node-cache-app/compare/v2.11.3...v2.12.0)

#### Added

- `ciliumLocalRedirectPolicy.enabled` controls the CiliumLocalRedirectPolicy. When unset, it follows `ciliumNetworkPolicy.enabled` as before.

#### Changed

- `ciliumNetworkPolicy.enabled` now switches between a least-privilege CiliumNetworkPolicy and a narrowed NetworkPolicy, replacing the NetworkPolicy that allowed all egress. Rules are overridable through `ciliumNetworkPolicy.egress` and `ciliumNetworkPolicy.ingress`.

### net-exporter [v1.25.1...v1.26.1](https://github.com/giantswarm/net-exporter/compare/v1.25.1...v1.26.1)

#### Changed

- Move the CiliumNetworkPolicy rule overrides from `networkPolicy.cilium` to `ciliumNetworkPolicy`.
- Narrow the CiliumNetworkPolicy to least privilege and make its rules overridable from values.
- Get the pod IP from the Downward API instead of a UDP dial to `8.8.8.8`.

#### Removed

- Remove the unused `controlPlaneSubnets` value.

### network-policies [v0.6.0...v0.6.1](https://github.com/giantswarm/network-policies-app/compare/v0.6.0...v0.6.1)

#### Added

- Add `allowEgressToDNS.nodeLocal` to allow DNS to a resolver on the node itself, such as AKS LocalDNS.

#### Changed

- Align the chart `appVersion` with the chart version.

### node-exporter [v1.21.1...v1.21.2](https://github.com/giantswarm/node-exporter-app/compare/v1.21.1...v1.21.2)

#### Added

- Add a `policies.kyverno.io/v1` PolicyException next to the `kyverno.io/v2` one, so the exception also applies to the CEL (ValidatingPolicy) versions of the policies. The CEL one is always rendered; set `kyvernoPolicyExceptions.legacy.enabled: false` to stop rendering the legacy one.
- Label the `kyverno.io/v2` PolicyException with `policy.giantswarm.io/migrated-to-cel: "true"`, to mark it as migrated to CEL.

### observability-bundle [v3.8.1...v3.9.0](https://github.com/giantswarm/observability-bundle/compare/v3.8.1...v3.9.0)

#### Added

- KSM custom resource state: Add `info` metric for Cilium `CiliumClusterwideNetworkPolicy`, one series per policy with its `name` as label.

#### Changed

- Update architect to v10.18.0 (giantswarm/observability-bundle#523)
- Update `prometheus-operator-crd` to 25.0.0 (Prometheus Operator CRDs v0.95.2).
- Update `kube-prometheus-stack` to 25.0.0 (chart 93.5.0, Prometheus Operator v0.95.2).

### prometheus-blackbox-exporter [v0.11.0...v0.12.0](https://github.com/giantswarm/prometheus-blackbox-exporter-app/compare/v0.11.0...v0.12.0)

#### Changed

- The DaemonSet tolerates every `NoSchedule` taint, so it runs on all nodes, including dedicated node pools with their own taints. It only tolerated the control-plane and `kubernetes.io/arch=arm64` taints before.

### security-bundle [v2.5.0...v2.6.0](https://github.com/giantswarm/security-bundle/compare/v2.5.0...v2.6.0)

#### Added

- Add the `bundle.giantswarm.io/member-chart` label with the chart name to each member `OCIRepository`, so a member can be found by label.

#### Changed

- Update `kyverno` (app) to v0.26.3.
- Update `policy-api` (app) to v0.1.19.
- Update `falco` (app) to v0.15.0.
- Update `kubescape` (app) to v0.3.0.
- Update `starboard-exporter` (app) to v1.3.4.
- Update `trivy` (app) to v0.18.2.
- Update `trivy-operator` (app) to v0.16.0.
- Raise the `kubescape` upgrade timeout from 15m to 30m. Its node-agent DaemonSet updates one node at a time, so upgrades on clusters with about 15 nodes or more ran past 15m. Flux then rolled back to kubescape 0.1.x, which can't read the storage data that 0.2.x had already migrated, and every later upgrade attempt failed.
