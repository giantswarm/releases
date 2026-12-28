# :zap: Giant Swarm Release v35.5.0 for CAPA :zap:

This release fixes Karpenter not launching nodes for pods that request more than about 12.5Gi of `ephemeral-storage` (the previous limit with the default root volume size). It updates cluster-aws to v10.6.1. Upgrading to this release replaces all Karpenter nodes, as their `EC2NodeClass` changes. This release also restores control-plane metrics (API server, kubelet, kube-controller-manager and kube-scheduler) on workload clusters that run kube-prometheus-stack outside the `kube-system` namespace, by updating observability-bundle to v3.5.1. kube-prometheus-stack-app stays at v24.0.0, so Prometheus and Alertmanager still do not start on clusters where they are enabled. Release v36.2.1 and later fix that, but no v36 or v37 release has the Karpenter fix or the control-plane metrics fix yet.

### Components

- cluster-aws from v10.6.0 to v10.6.1
- Flatcar from v4757.2.2 to [v4757.2.6](https://www.flatcar.org/releases/#release-4757.2.6)
- Kubernetes from v1.35.9 to [v1.35.12](https://github.com/kubernetes/kubernetes/blob/master/CHANGELOG/CHANGELOG-1.35.md#v1.35.12)
- os-tooling from v1.36.0 to v1.42.1

### cluster-aws [v10.6.0...v10.6.1](https://github.com/giantswarm/cluster-aws/compare/v10.6.0...v10.6.1)

#### Fixed

- Karpenter: Estimate a node's `ephemeral-storage` from the volume that holds the kubelet root dir. Node pools mark the `/var/lib` volume (`/dev/xvdd`) as `rootVolume` instead of the OS volume, and node pools with `kubeletVolume: instanceStore` set `instanceStorePolicy: RAID0`. Before, Karpenter did not launch nodes for pods requesting more than about 12.5Gi of `ephemeral-storage` (with the default `rootVolumeSizeGB`). This replaces existing Karpenter nodes, even without an OS image change, as their `EC2NodeClass` drifts.

### Apps

- aws-ebs-csi-driver from v4.3.2 to v4.4.0
- aws-nth-bundle from v2.1.1 to v2.2.0
- cert-exporter from v2.12.1 to v2.14.2
- cert-manager from v4.1.1 to v4.3.0
- cert-manager-crossplane-resources from v0.2.0 to v0.3.0
- cilium from v1.5.2 to v1.5.5
- cilium-servicemonitors from v0.2.0 to v0.3.0
- cloud-provider-aws from v2.1.0 to v2.3.0
- cluster-autoscaler from v2.0.5 to v2.2.0
- coredns from v1.34.0 to v1.36.1
- etcd-defrag from v1.2.12 to v1.2.14
- etcd-k8s-res-count-exporter from v1.10.14 to v1.10.15
- external-dns from v3.6.1 to v3.8.0
- external-dns-crossplane-resources from v0.4.0 to v0.5.0
- k8s-audit-metrics from v0.10.13 to v0.10.15
- k8s-dns-node-cache from v2.11.0 to v2.12.0
- metrics-server from v2.8.0 to v2.8.2
- net-exporter from v1.24.1 to v1.26.1
- network-policies from v0.3.2 to v0.6.1
- node-exporter from v1.21.0 to v1.22.0
- observability-bundle from v3.5.0 to v3.10.0
- prometheus-blackbox-exporter from v0.10.0 to v0.13.0
- security-bundle from v2.4.0 to v2.7.0
- teleport-kube-agent from v0.12.0 to v0.13.1

### aws-ebs-csi-driver [v4.3.2...v4.4.0](https://github.com/giantswarm/aws-ebs-csi-driver-app/compare/v4.3.2...v4.4.0)

#### Added

- Add `cluster.x-k8s.io/cluster-name` label to the HelmReleases.

#### Changed

- Update upstream `aws-ebs-csi-driver` chart to v2.68.1.

#### Fixed

- Allow Alloy to scrape the EBS CSI controller metrics ports, which the `default-deny-all` network policy of `network-policies-app` blocked.
- Label the controller ServiceMonitors with the team label so that Alloy scrapes them, and scrape them every 60 seconds instead of every 15.

### aws-nth-bundle [v2.1.1...v2.2.0](https://github.com/giantswarm/aws-nth-bundle/compare/v2.1.1...v2.2.0)

#### Added

- Label the member `OCIRepository` with `bundle.giantswarm.io/member-chart: aws-node-termination-handler`, so a reservation can find it.

#### Changed

- Run the E2E test suites automatically on release PRs by adding `.github/release-pr-body.md`.
- Replace `ociRepositoryUrl` with `apps.awsNodeTerminationHandler` (`chartName`, `version`), like the other bundles. The OCI URL is now derived from `chartName` (`oci://gsoci.azurecr.io/charts/giantswarm/<chartName>`), so a value that pointed to another registry or path needs another way to be set.
- The tag comes from `apps.awsNodeTerminationHandler.version`, which falls back to the chart `appVersion` when empty (the default), so releases keep moving the tag as before. The rendered `OCIRepository` is otherwise unchanged.

#### Fixed

- Fix the broken upstream chart link in the README: the chart moved from `aws/eks-charts` to `aws/aws-node-termination-handler`.
- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.

### cert-exporter [v2.12.1...v2.14.2](https://github.com/giantswarm/cert-exporter/compare/v2.12.1...v2.14.2)

#### Added

- Add a `policies.kyverno.io/v1` PolicyException next to the `kyverno.io/v2` one, so the exception also applies to the CEL (ValidatingPolicy) versions of the policies. The CEL one is always rendered; set `kyvernoPolicyExceptions.legacy.enabled: false` to stop rendering the legacy one.
- Label the `kyverno.io/v2` PolicyException with `policy.giantswarm.io/migrated-to-cel: "true"`, to mark it as migrated to CEL.
- `daemonset.updateStrategy` Helm value to configure the DaemonSet update strategy.
- `fingerprint` label (first 16 hex characters of the certificate's SHA-256 fingerprint) on `cert_exporter_not_after` and `cert_exporter_secret_not_after`.

#### Changed

- The DaemonSet rolling update replaces up to 10% of the pods at a time by default (previously one pod at a time), so the rollout finishes within the Helm timeout on large workload clusters.
- `/metrics` now logs gather and encoding errors (such as a dropped duplicate series) instead of discarding them silently.
- A truly identical certificate duplicated within one secret key or file is reported once, without producing a gather error on every scrape.

#### Fixed

- Only render the `policies.kyverno.io/v1` PolicyException when the cluster serves that API, so the chart installs on clusters without the CEL PolicyException CRD.
- Certificates sharing a serial number in one secret key or file no longer collide into one series. Previously only the first, expired certificate was exported.
- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.

### cert-manager [v4.1.1...v4.3.0](https://github.com/giantswarm/cert-manager-app/compare/v4.1.1...v4.3.0)

#### Added

- cert-manager-giantswarm-clusterissuer: Allow setting `cnameStrategy` per DNS01 solver with `acme.dns01.cloudflare.cnameStrategy`, `acme.dns01.route53.cnameStrategy` and `acme.dns01.azureDNS.cnameStrategy`, so a `_acme-challenge` CNAME can delegate the challenge to a zone the solver can write to.

#### Changed

- The ACME HTTP-01 solver of the `letsencrypt-giantswarm` ClusterIssuer now uses Gateway API (`gatewayHTTPRoute`) instead of an Ingress, and targets Envoy Gateway.
- Use `imagePullPolicy: IfNotPresent` for the `cert-manager-giantswarm-clusterissuer` hook Job, so a retried Helm hook reuses the image already present on the node instead of downloading it again.
- Run the E2E test suites automatically on release PRs by adding `.github/release-pr-body.md`.
- Increase clusterIssuer job memory limit from 250Mi to 512Mi.

#### Removed

- `giantSwarmClusterIssuer.acme.http01.enabled` and `giantSwarmClusterIssuer.acme.http01.ingressClassName` (which defaulted to `nginx`). Setting either now fails the Helm render with a message pointing at the replacement values.

#### Fixed

- Re-release `cert-manager` v4.2.0: CI didn't run properly on the release, and chart versions drifted since then.
- Use server-side apply in the `cert-manager-giantswarm-clusterissuer` hook Job, so its memory no longer grows with the number of CRDs in the cluster and it stops being OOMKilled on clusters with many CRDs.
- Trim the `helm.sh/chart` label of the Giant Swarm resources (VPAs, PodLogs, proxy ConfigMap) to end on an alphanumeric character. A long dev version cut at 63 characters could end on a `.`, and the API server rejected the resource.

### cert-manager-crossplane-resources [v0.2.0...v0.3.0](https://github.com/giantswarm/cert-manager-crossplane-resources/compare/v0.2.0...v0.3.0)

#### Added

- Read the AWS account ID, partition, and OIDC domains from the `<clusterName>-crossplane-config` ConfigMap if `providers.aws.accountID`, `providers.aws.partition`, or `providers.aws.oidc.domain` is empty. This supports EKS clusters, whose OIDC domain is only known once the cluster is provisioned. Explicitly set values take precedence over the ConfigMap.

#### Changed

- Restrict AWS provider permissions for `ChangeResourceRecordSets` to TXT records related to acme challenges.
- Create a dedicated role for azure to reduce permissions to TXT records only.

### cilium [v1.5.2...v1.5.5](https://github.com/giantswarm/cilium-app/compare/v1.5.2...v1.5.5)

#### Changed

- Upgrade Cilium to [v1.19.11](https://github.com/cilium/cilium/releases/tag/v1.19.11).
- The release workflows authenticate as the `giantswarm-release` GitHub App instead of the shared taylorbot account (giantswarm/giantswarm#2280).
- Upgrade Cilium to [v1.19.10](https://github.com/cilium/cilium/releases/tag/v1.19.10).
- Upgrade Cilium to [v1.19.9](https://github.com/cilium/cilium/releases/tag/v1.19.9).
- Exclude the Lens namespace label `k8slens-edit-resource-version` from identity computation.

### cilium-servicemonitors [v0.2.0...v0.3.0](https://github.com/giantswarm/cilium-servicemonitors-app/compare/v0.2.0...v0.3.0)

#### Added

- Optionally scrape the Hubble flow metrics of the Cilium agents (`hubbleMetrics.enabled`, off by default).
- Declare the `io.giantswarm.application.managed` (`true`) annotation, the last field this

#### Fixed

- Relabeling settings are lists validated against the relabel config, and `releaseLabel` is declared.
- Set the team label from the chart annotation.
- Align the chart `appVersion` with the chart version.
- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.

### cloud-provider-aws [v2.1.0...v2.3.0](https://github.com/giantswarm/aws-cloud-controller-manager-app/compare/v2.1.0...v2.3.0)

#### Added

- Add E2E tests

#### Changed

- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.
- Chart: Update to upstream v1.37.0.
- Add `io.giantswarm.application.audience: all` annotation to publish the app to the customer Backstage catalog.
- Migrate chart metadata annotations to `io.giantswarm.application.*` format.
- Chart: Update to upstream v1.36.1.

### cluster-autoscaler [v2.0.5...v2.2.0](https://github.com/giantswarm/cluster-autoscaler-app/compare/v2.0.5...v2.2.0)

#### Changed

- Chart: Update to upstream v1.37.0.
- Chart: Update to upstream v1.36.2.
- Chart: Update to upstream v1.36.1.

#### Fixed

- RBAC: Allow reading `infrastructure.cluster.x-k8s.io` resources when `clusterAPI.enabled` is set.
- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.

### coredns [v1.34.0...v1.36.1](https://github.com/giantswarm/coredns-app/compare/v1.34.0...v1.36.1)

#### Added

- Add `controlPlane.updateStrategy` and `workers.updateStrategy`, which hold the update strategy defaults per Deployment. The shared `updateStrategy` is kept for backward compatibility and takes precedence where set.
- Support the forward `max_age` option (#528)

#### Changed

- Disable SERVFAIL caching in the public zone by default. CoreDNS 1.15 also caches the SERVFAIL it returns on an upstream timeout, which turns each lost upstream query into failures for every client of that name. `additionalZones` entries with `forward` get the same default.
- Prepare for generated CI, which publishes only to `default-catalog` and drops `giantswarm-catalog`: move the ATS kind config to `.ats/kind-config.yaml` and make the values schema strict.
- Replace the allow-all egress NetworkPolicy with a least-privilege CiliumNetworkPolicy, with rules overridable through `ciliumNetworkPolicy.egress` and `ciliumNetworkPolicy.ingress`. A narrowed NetworkPolicy is rendered when `ciliumNetworkPolicy.enabled` is false.
- Set the default `maxUnavailable` to `0` for the control plane, so a rollout starts a new CoreDNS pod and waits for it to be ready before it removes the old one. This keeps the single-replica `coredns-controlplane` Deployment available during upgrades, and needs room for one extra pod. The workers use `25%` for both `maxUnavailable` and `maxSurge`.
- Set `maxSurge` explicitly and fall back to `maxUnavailable: 1` when both are `0`, which Kubernetes rejects.
- Restrict `updateStrategy.type` to the Deployment types `RollingUpdate` and `Recreate`, and drop `rollingUpdate` with `Recreate`.
- Update `coredns` image to [1.15.0](https://github.com/coredns/coredns/releases/tag/v1.15.0).
- Update gsoci.azurecr.io/giantswarm/docker-kubectl to v1.37.1 (#520)

#### Fixed

- Render the cache `minTTL` options when set to `0`.
- Reject a cache `ttl` of `0` in the values schema, which CoreDNS refuses at startup. Values that set `success.ttl`, `denial.ttl` or `cache.ttl` to `0` now fail the upgrade: use `disable.success` or `disable.denial` to turn caching off.
- Render forward integer options when set to `0` (#528)
- Validate `additionalZones` cache, forward, kubernetes, log and loadbalance blocks against the public and cluster zone schemas (#528)

### etcd-defrag [v1.2.12...v1.2.14](https://github.com/giantswarm/etcd-defrag-app/compare/v1.2.12...v1.2.14)

#### Changed

- Chart: Update dependency ahrtr/etcd-defrag to v0.48.0. ([#193](https://github.com/giantswarm/etcd-defrag-app/pull/193))
- Chart: Update dependency ahrtr/etcd-defrag to v0.46.0. ([#156](https://github.com/giantswarm/etcd-defrag-app/pull/156))

### etcd-k8s-res-count-exporter [v1.10.14...v1.10.15](https://github.com/giantswarm/etcd-kubernetes-resources-count-exporter/compare/v1.10.14...v1.10.15)

#### Added

- Add a `policies.kyverno.io/v1` PolicyException next to each `kyverno.io/v2` one, so the exceptions also apply to the CEL (ValidatingPolicy) versions of the policies. The CEL ones are always rendered; set `kyvernoPolicyExceptions.legacy.enabled: false` to stop rendering the legacy ones.
- Label the `kyverno.io/v2` PolicyExceptions with `policy.giantswarm.io/migrated-to-cel: "true"`, to mark them as migrated to CEL.

#### Changed

- Go: Update dependencies.
- `kyvernoPolicyExceptions.enabled: false` now also turns off the `<release>-exceptions` PolicyException.

#### Fixed

- Fix ARM64 images.
- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.

### external-dns [v3.6.1...v3.8.0](https://github.com/giantswarm/external-dns-app/compare/v3.6.1...v3.8.0)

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
- Upgrade external-dns to [v0.23.0](https://github.com/kubernetes-sigs/external-dns/releases/tag/v0.23.0).
- Sync to upstream helm chart [1.23.0](https://github.com/kubernetes-sigs/external-dns/releases/tag/external-dns-helm-chart-1.23.0).

#### Fixed

- Grant cluster-scoped read access to Gateway API `listenersets` when `enableGatewayListenerSets` is set together with `namespaced`. ExternalDNS always watches ListenerSets cluster-wide, so the namespaced `Role` was not enough and ExternalDNS failed to sync.
- Grant cluster-scoped read access to `namespaces` when `namespaced` and `gatewayNamespace` are set with a Gateway source. ExternalDNS lists Namespaces cluster-wide for Gateway sources even with `--gateway-namespace`, so without the `ClusterRole` it failed to sync.
- Grant cluster-scoped read access to Gateway API `gateways` when `namespaced` is set with a Gateway source and no `gatewayNamespace`. ExternalDNS lists Gateways in `--gateway-namespace` and ignores `--namespace`, so without `gatewayNamespace` it lists them cluster-wide and the namespaced `Role` was not enough.
- Grant cluster-scoped `list`/`watch` on `nodes` when `namespaced` is set with the `node`, `pod` or `service` source. ExternalDNS lists Nodes cluster-wide for these sources, so without the `ClusterRole` it failed to sync. For `service` this only applies when the new `serviceTypeFilter` value is empty or includes `NodePort`.
- Name the cluster-scoped `ClusterRole`s and `ClusterRoleBinding`s of a namespaced install after the release namespace as well (`<fullname>-<namespace>-<suffix>`), so namespaced releases with the same name in different namespaces no longer conflict. The existing `<fullname>-namespaces` objects are replaced on upgrade.
- Values schema: accept the values the Giant Swarm platform injects that the stricter schema from 3.7.0 rejected with `values-schema-violation`: `managementCluster`, `global.podSecurityStandards`, and the `externalDNSIP` and `helm` cluster values cluster-apps-operator sets for private clusters and the management cluster. `global` now allows additional properties.
- CRD install job: bump the `kubectl-apply-job` dependency to 0.14.0, whose fallback image is `gsoci.azurecr.io/giantswarm/docker-kubectl` instead of `quay.io/giantswarm/docker-kubectl:1.26.0`, which quay.io now refuses with 401.
- Values schema: accept arbitrary keys again in free-form maps and pass-through Kubernetes objects (annotations, labels, `nodeSelector`, `affinity`, security contexts, probes, resources, `extraArgs` as a map, `tlsConfig`, `secretConfiguration.data`), and `name` in `imagePullSecrets` items. This broke installs, for example with the IRSA `eks.amazonaws.com/role-arn` service account annotation on CAPA.
- Values schema: accept the `aws` values that cluster-aws still sets. They have no effect.

### external-dns-crossplane-resources [v0.4.0...v0.5.0](https://github.com/giantswarm/external-dns-crossplane-resources/compare/v0.4.0...v0.5.0)

#### Added

- Chart metadata: add `keywords`.
- Add CI values file so the chart renders during the build validation.
- Add `aws.managedDomain` to limit Route53 record changes to that domain and its subdomains.

#### Fixed

- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.

### k8s-audit-metrics [v0.10.13...v0.10.15](https://github.com/giantswarm/k8s-audit-metrics/compare/v0.10.13...v0.10.15)

#### Added

- Add a `policies.kyverno.io/v1` PolicyException next to the `kyverno.io/v2` one, so the exception also applies to the CEL (ValidatingPolicy) versions of the policies. The CEL one is always rendered; set `kyvernoPolicyExceptions.legacy.enabled: false` to stop rendering the legacy one.
- Add the `kyvernoPolicyExceptions.enabled` value (default `true`) to turn off both PolicyExceptions.
- Label the `kyverno.io/v2` PolicyException with `policy.giantswarm.io/migrated-to-cel: "true"`, to mark it as migrated to CEL.

#### Changed

- Remove `require-ro-rootfs` from the CEL PolicyException.
- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.
- Docs: Update links.
- Go: Update dependencies.

#### Fixed

- Set `readOnlyRootFilesystem` on the container instead of the pod, where it is not a valid field. The root filesystem is now read-only, as `securityContext.readOnlyRootFilesystem: true` intended.
- Fix ARM64 images.

### k8s-dns-node-cache [v2.11.0...v2.12.0](https://github.com/giantswarm/k8s-dns-node-cache-app/compare/v2.11.0...v2.12.0)

#### Added

- `ciliumLocalRedirectPolicy.enabled` controls the CiliumLocalRedirectPolicy. When unset, it follows `ciliumNetworkPolicy.enabled` as before.
- Chart metadata: add `io.giantswarm.application.managed` annotation (`"true"`).
- Chart metadata: add `keywords`.

#### Changed

- `ciliumNetworkPolicy.enabled` now switches between a least-privilege CiliumNetworkPolicy and a narrowed NetworkPolicy, replacing the NetworkPolicy that allowed all egress. Rules are overridable through `ciliumNetworkPolicy.egress` and `ciliumNetworkPolicy.ingress`.
- Prepare the repository for generated CI: publish only to `default-catalog` (no longer to `giantswarm-catalog`), make the ATS tests independent of the App CR and move the kind configuration to `.ats/kind-config.yaml`, and mark `resources` and `updateStrategy` as free-form for the generated values schema.

#### Fixed

- Scrape node-cache metrics once instead of twice.
- Remove `readOnlyRootFilesystem` from the pod security context, where it is not a valid field.
- Make the DNS Service redirected by the `CiliumLocalRedirectPolicy` configurable.
- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.

### metrics-server [v2.8.0...v2.8.2](https://github.com/giantswarm/metrics-server-app/compare/v2.8.0...v2.8.2)

#### Added

- Add a PolicyException for the Kyverno CEL policies.
- Label the `kyverno.io/v2` PolicyException with `policy.giantswarm.io/migrated-to-cel: "true"`, to mark it as migrated to CEL.

#### Changed

- Move the PolicyExceptions to `kube-system`.
- Updated test pipeline components
- Update architect to v10.18.0 (giantswarm/metrics-server-app#374)

#### Fixed

- Allow metrics-server to reach the kubelet port of private IP addresses in its CiliumNetworkPolicy. While a node joins or leaves the cluster, Cilium does not count its IP address as part of the cluster, so the scrapes of that node were denied and counted as network policy drops.
- Fix ABS config to not override AppVersion in Chart.yaml
- Trim trailing separators from the `helm.sh/chart` label so long generated chart versions truncated to 63 characters remain valid Kubernetes label values.

### net-exporter [v1.24.1...v1.26.1](https://github.com/giantswarm/net-exporter/compare/v1.24.1...v1.26.1)

#### Added

- Add the `daemonset.updateStrategy` value to configure the update strategy of the DaemonSet.

#### Changed

- Move the CiliumNetworkPolicy rule overrides from `networkPolicy.cilium` to `ciliumNetworkPolicy`.
- Narrow the CiliumNetworkPolicy to least privilege and make its rules overridable from values.
- Get the pod IP from the Downward API instead of a UDP dial to `8.8.8.8`.
- Stop restarting all DaemonSet pods on every upgrade, only when the pod template changes.
- Roll out DaemonSet updates to 10% of the pods at a time by default, so that the rollout finishes within the Helm timeout on large workload clusters.
- Move the image base to alpine 3.24.2.
- Prepare for devctl-generated CI: keep the `control-plane-catalog` publish in `.circleci/custom.yml` and the go deps grouping in `renovate-custom.json5`.

#### Removed

- Remove the unused `controlPlaneSubnets` value.

#### Fixed

- Bump `golang.org/x/net` to v0.61.0 to fix CVE-2026-78663.

### network-policies [v0.3.2...v0.6.1](https://github.com/giantswarm/network-policies-app/compare/v0.3.2...v0.6.1)

#### Added

- Add `allowEgressToDNS.nodeLocal` to allow DNS to a resolver on the node itself, such as AKS LocalDNS.
- Add `denyByDefault.clusterWide` to replace the per-namespace default deny with a single clusterwide policy, with the namespace opt-out label `policy.giantswarm.io/default-deny: "false"`.
- Add `denyByDefault.clusterWide.allowDNS` to allow DNS egress for every namespace the clusterwide deny covers.
- Add five standard allows, always rendered and purely additive, each selecting the namespaces labelled `policy.giantswarm.io/allow-<dns|kube-apiserver|webhook-ingress|ingress-controller|metrics-scraping>: "true"`, and `standardAllows.webhookIngress.fromEntities` for the webhook ingress source.
- Add the `clusterwide-deny` E2E test suite for the clusterwide default deny, its opt-out label, the Same-namespace policy and the standard allow labels.
- Add `hubbleRelay` to allow the AKS ACNS `hubble-relay` through the default deny.
- Add `allowEgressToUpstreamDNS` to allow pods with `dnsPolicy: Default` to reach upstream DNS resolvers.
- Add `azureWorkloadIdentityWebhook` to allow the AKS workload identity webhook through the default deny.

#### Changed

- Align the chart `appVersion` with the chart version.
- Move the chart to `helm/network-policies` to match its name, in preparation for devctl-generated CI.

### node-exporter [v1.21.0...v1.22.0](https://github.com/giantswarm/node-exporter-app/compare/v1.21.0...v1.22.0)

#### Added

- Add a `policies.kyverno.io/v1` PolicyException next to the `kyverno.io/v2` one, so the exception also applies to the CEL (ValidatingPolicy) versions of the policies. The CEL one is always rendered; set `kyvernoPolicyExceptions.legacy.enabled: false` to stop rendering the legacy one.
- Label the `kyverno.io/v2` PolicyException with `policy.giantswarm.io/migrated-to-cel: "true"`, to mark it as migrated to CEL.

#### Changed

- Stop collecting per-node series nobody reads: pod network interfaces in the network and ethtool collectors, ethtool stats other than the AWS ENA allowance counters, systemd units and sockets other than the units alerts and runbooks check, `node_filesystem_readonly`, `node_filesystem_device_error`, `node_scrape_collector_duration_seconds` and the XFS collector (giantswarm/giantswarm#38930).
- Render the network policy only when the exporter runs on the pod network, and allow metrics scraping only from the monitoring agent.
- The DaemonSet rolls out 10% of the pods at a time by default (`updateStrategy.rollingUpdate.maxUnavailable: "10%"`, previously `1`). Upgrades on large workload clusters now finish within the Helm timeout. `maxUnavailable` accepts an integer or a percentage.

#### Fixed

- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.

### observability-bundle [v3.5.0...v3.10.0](https://github.com/giantswarm/observability-bundle/compare/v3.5.0...v3.10.0)

#### Added

- Add the `bundle.giantswarm.io/member-chart` label with the chart name to each member `OCIRepository`, so a member can be found by label.
- KSM custom resource state: Add `info` metric for Cilium `CiliumClusterwideNetworkPolicy`, one series per policy with its `name` as label.
- KSM custom resource state: Add `status_parent_accepted` and `status_parent_resolved_refs` gauges for Gateway API `HTTPRoute`, one series per parent with the condition `reason` as label.
- KSM custom resource state: Add `target_info` and `status_ancestor_accepted` metrics for Envoy Gateway `SecurityPolicy`, `BackendTrafficPolicy`, `ClientTrafficPolicy` and `EnvoyExtensionPolicy`.

#### Changed

- Update `kube-prometheus-stack` to 25.0.1 (chart 93.5.0, Prometheus Operator v0.95.2).
- Update architect to v10.18.0 (giantswarm/observability-bundle#523)
- Update `prometheus-operator-crd` to 25.0.0 (Prometheus Operator CRDs v0.95.2).
- Update `kube-prometheus-stack` to 25.0.0 (chart 93.5.0, Prometheus Operator v0.95.2).
- Update `alloy` apps to 0.25.0 (Alloy v1.21.3).
- `mimir.rules.kubernetes` now recovers after a Mimir outage during a leader change.
- `loki_write_*` metrics no longer carry the `tenant` label.
- Override `CAdvisor` default scrape interval from 10s to 60s in kube-prometheus-stack.
- *!Breaking change*: Turn `apps.<appName>.dependsOn` from a list into a map from dependency name to `true`/`false`, so that a provider can turn off a single dependency (for example `kyverno-crds` on clusters without the security bundle) instead of overriding the whole list.

#### Fixed

- Collect kubelet, API server, controller manager and scheduler metrics when `kube-prometheus-stack` runs outside `kube-system`.
- KSM custom resource state: Pin Flux resources to explicit API versions (`v1`, `v2` for `HelmRelease`, `v1beta3` for `Alert` and `Provider`) instead of `"*"`, which made kube-state-metrics watch every served version and emit duplicate series. `OCIRepository` moves from `v1beta2`, which Flux 2.8 removes, to `v1`. `ImagePolicy`, `ImageRepository` and `ImageUpdateAutomation` now use `image.toolkit.fluxcd.io/v1`, which needs Flux 2.7 or newer.
- KSM custom resource state: Read the Flux `HelmRelease` `revision` label from `status.history[0].chartVersion`, as `status.lastAppliedRevision` no longer exists in the `v2` API and the label was always empty.

### prometheus-blackbox-exporter [v0.10.0...v0.13.0](https://github.com/giantswarm/prometheus-blackbox-exporter-app/compare/v0.10.0...v0.13.0)

#### Added

- Add the `daemonsetUpdateStrategy` value to set the update strategy of the DaemonSet.

#### Changed

- The `http_2xx_egress` module sends HEAD requests instead of GET. The internet egress probes of github.com, grafana.com and www.giantswarm.io downloaded 540 KB, 1.7 MB and 116 KB on every probe, from every node every 30s, about 6.8 GB per node per day, which is billed per GB where nodes sit behind a NAT gateway (for example on AWS). A HEAD request still checks DNS, TCP, TLS and the HTTP status, and downloads no body, but it no longer catches a path that completes the handshake and stalls on a large response. A probe that runs out of time no longer ends with `probe_http_status_code` 200 and `probe_success` 0, it reports 0 for the status code. Installations that set `method` for `http_2xx_egress` in their custom values keep it; a copy without `method` now sends HEAD too, and a copy with a different name, such as a proxy variant, is not changed.
- The DaemonSet tolerates every `NoSchedule` taint, so it runs on all nodes, including dedicated node pools with their own taints. It only tolerated the control-plane and `kubernetes.io/arch=arm64` taints before.
- The DaemonSet replaces up to 10% of its pods at a time during an update (`rollingUpdate.maxUnavailable: 10%`). An update replaced one pod at a time, so it exceeded the Helm release timeout on large workload clusters.

#### Fixed

- The DaemonSet omits `updateStrategy` when `daemonsetUpdateStrategy` is unset, for example overridden to `null`, instead of rendering `updateStrategy: null`.
- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.

### security-bundle [v2.4.0...v2.7.0](https://github.com/giantswarm/security-bundle/compare/v2.4.0...v2.7.0)

#### Added

- Add the `bundle.giantswarm.io/member-chart` label with the chart name to each member `OCIRepository`, so a member can be found by label.

#### Changed

- Update `kyverno-policies` (app) to v0.29.0.
- Update `starboard-exporter` (app) to v1.3.6.
- Update `kyverno` (app) to v0.26.3.
- Update `policy-api` (app) to v0.1.19.
- Update `falco` (app) to v0.15.0.
- Update `kubescape` (app) to v0.3.0.
- Update `starboard-exporter` (app) to v1.3.4.
- Update `trivy` (app) to v0.18.2.
- Update `trivy-operator` (app) to v0.16.0.
- Raise the `kubescape` upgrade timeout from 15m to 30m. Its node-agent DaemonSet updates one node at a time, so upgrades on clusters with about 15 nodes or more ran past 15m. Flux then rolled back to kubescape 0.1.x, which can't read the storage data that 0.2.x had already migrated, and every later upgrade attempt failed.
- *!Breaking change*: Turn `apps.<appName>.dependsOn` from a list into a map from dependency name to `true`/`false`, so that a provider can turn off a single dependency (for example `cilium` on clusters where the provider manages the CNI) instead of overriding the whole list.
- Update `trivy` (app) to v0.18.1.
- Update `falco` (app) to v0.14.1.
- Update `policy-api` (app) to v0.1.0.
- Update `kyverno-crds` (app) to v1.19.2.
- Update `kyverno` (app) to v0.26.1.
  - This release includes a new Kyverno minor version. Please refer to the upstream release notes for the latest changes:
  - https://github.com/kyverno/kyverno/releases/tag/v1.19.0
  - https://github.com/kyverno/kyverno/releases/tag/v1.19.1
  - https://github.com/kyverno/kyverno/releases/tag/v1.19.2
- Update `kyverno-policies` (app) to v0.28.19.
- Update `starboard-exporter` (app) to v1.2.43.

#### Fixed

- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.

### teleport-kube-agent [v0.12.0...v0.13.1](https://github.com/giantswarm/teleport-kube-agent-app/compare/v0.12.0...v0.13.1)

#### Changed

- Replaced the allow-all network policy with a least-privilege `CiliumNetworkPolicy`, keeping a narrowed `NetworkPolicy` as fallback when Cilium policies are disabled. Agents serving applications or databases can reach them anywhere in the cluster.
- Updated `teleport-kube-agent` to upstream version `v18.11.18`.
- Updated `teleport-kube-agent` to upstream version `v18.11.10`.
- Updated `teleport-kube-agent` to upstream version `v18.11.12`.
