# :zap: Giant Swarm Release v37.0.0 for CAPA :zap:

## Changes compared to v36.3.0

### Components

- Kubernetes from v1.36.7 to [v1.37.3](https://github.com/kubernetes/kubernetes/blob/master/CHANGELOG/CHANGELOG-1.37.md#v1.37.3)

### Apps

- cloud-provider-aws from v2.2.0 to v2.3.0
- cluster-autoscaler from v2.1.2 to v2.2.0

### cloud-provider-aws [v2.2.0...v2.3.0](https://github.com/giantswarm/aws-cloud-controller-manager-app/compare/v2.2.0...v2.3.0)

#### Changed

- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.
- Chart: Update to upstream v1.37.0.

### cluster-autoscaler [v2.1.2...v2.2.0](https://github.com/giantswarm/cluster-autoscaler-app/compare/v2.1.2...v2.2.0)

#### Changed

- Chart: Update to upstream v1.37.0.
