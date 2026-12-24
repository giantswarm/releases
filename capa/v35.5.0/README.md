# :zap: Giant Swarm Release v35.5.0 for CAPA :zap:

This release fixes Karpenter not launching nodes for pods that request more than about 12.5Gi of `ephemeral-storage` (the previous limit with the default root volume size). It updates cluster-aws to v10.6.1. Upgrading to this release replaces all Karpenter nodes, as their `EC2NodeClass` changes. This release also restores control-plane metrics (API server, kubelet, kube-controller-manager and kube-scheduler) on workload clusters that run kube-prometheus-stack outside the `kube-system` namespace, by updating observability-bundle to v3.5.1. kube-prometheus-stack-app stays at v24.0.0, so Prometheus and Alertmanager still do not start on clusters where they are enabled. Release v36.2.1 and later fix that, but no v36 or v37 release has the Karpenter fix or the control-plane metrics fix yet.

## Changes compared to v35.4.0

### Components

- cluster-aws from v10.6.0 to v10.6.1

### cluster-aws [v10.6.0...v10.6.1](https://github.com/giantswarm/cluster-aws/compare/v10.6.0...v10.6.1)

#### Fixed

- Karpenter: Estimate a node's `ephemeral-storage` from the volume that holds the kubelet root dir. Node pools mark the `/var/lib` volume (`/dev/xvdd`) as `rootVolume` instead of the OS volume, and node pools with `kubeletVolume: instanceStore` set `instanceStorePolicy: RAID0`. Before, Karpenter did not launch nodes for pods requesting more than about 12.5Gi of `ephemeral-storage` (with the default `rootVolumeSizeGB`). This replaces existing Karpenter nodes, even without an OS image change, as their `EC2NodeClass` drifts.

### Apps

- observability-bundle from v3.5.0 to v3.5.1

### observability-bundle [v3.5.0...v3.5.1](https://github.com/giantswarm/observability-bundle/compare/v3.5.0...v3.5.1)

#### Fixed

- Collect kubelet, API server, controller manager and scheduler metrics when `kube-prometheus-stack` runs outside `kube-system`.
