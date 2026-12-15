# :zap: Giant Swarm Release v37.1.0 for Azure :zap:

## Changes compared to v37.0.0

### Components

- cluster-azure from v10.7.0 to v10.7.1
- Kubernetes from v1.37.3 to [v1.37.4](https://github.com/kubernetes/kubernetes/blob/master/CHANGELOG/CHANGELOG-1.37.md#v1.37.4)
- os-tooling from v1.40.0 to v1.41.0

### cluster-azure [v10.7.0...v10.7.1](https://github.com/giantswarm/cluster-azure/compare/v10.7.0...v10.7.1)

#### Changed

- Chart: Pull the `cluster` dependency from `oci://gsoci.azurecr.io/charts/giantswarm` instead of the HTTP `cluster-catalog`.
- Reference control plane data disks by `/dev/disk/azure/data/by-lun/<lun>` instead of `/dev/disk/azure/scsi1/lun<lun>`, so that control plane nodes also find their etcd, containerd, and kubelet disks on VM sizes with an NVMe disk controller, such as the v6 sizes.

#### Removed

- Remove the unused `internal.teleport.version` value. No template read it.

#### Fixed

- Retry failed upgrades of the Azure `HelmRelease` objects indefinitely, consistent with other `cluster*` charts, so that one failed upgrade no longer leaves them stalled.

### Apps

- cilium-servicemonitors from v0.2.0 to v0.3.0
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

### security-bundle [v2.6.0...v2.7.0](https://github.com/giantswarm/security-bundle/compare/v2.6.0...v2.7.0)

#### Changed

- Update `kyverno-policies` (app) to v0.29.0.
- Update `starboard-exporter` (app) to v1.3.6.
