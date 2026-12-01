# :zap: Giant Swarm Release v37.0.0 for vSphere :zap:

## Changes compared to v36.3.0

### Components

- Kubernetes from v1.36.7 to [v1.37.3](https://github.com/kubernetes/kubernetes/blob/master/CHANGELOG/CHANGELOG-1.37.md#v1.37.3)

### Apps

- cloud-provider-vsphere from v2.5.1 to v2.6.0

### cloud-provider-vsphere [v2.5.1...v2.6.0](https://github.com/giantswarm/cloud-provider-vsphere-app/compare/v2.5.1...v2.6.0)

#### Changed

- Update dependency kubernetes/cloud-provider-vsphere to v1.37.0.
- Update architect to v10.12.2 (giantswarm/cloud-provider-vsphere-app#381)
- Update architect to v10.13.1 (giantswarm/cloud-provider-vsphere-app#383)
- Update architect to v10.13.2 (giantswarm/cloud-provider-vsphere-app#384)
- Update architect to v10.14.18 (giantswarm/cloud-provider-vsphere-app#390)
- Update architect to v10.15.1 (giantswarm/cloud-provider-vsphere-app#393)
- Update architect to v10.16.3 (giantswarm/cloud-provider-vsphere-app#394)
- Update architect to v10.16.5 (giantswarm/cloud-provider-vsphere-app#404)
- Update architect to v10.16.6 (giantswarm/cloud-provider-vsphere-app#406)
- Update architect to v10.16.7 (giantswarm/cloud-provider-vsphere-app#407)
- Update architect to v10.17.4 (giantswarm/cloud-provider-vsphere-app#410)

#### Fixed

- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.
