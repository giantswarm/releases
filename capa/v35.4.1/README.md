# :zap: Giant Swarm Release v35.4.1 for CAPA :zap:

This release restores control-plane metrics (API server, kubelet, kube-controller-manager and kube-scheduler) on workload clusters that run kube-prometheus-stack outside the `kube-system` namespace. It updates observability-bundle to v3.5.1. kube-prometheus-stack-app stays at v24.0.0, so Prometheus and Alertmanager still do not start on clusters where they are enabled. Release v36.2.1 and later fix that, but no v36 or v37 release has the control-plane metrics fix yet.

## Changes compared to v35.4.0


### Apps

- observability-bundle from v3.5.0 to v3.5.1

### observability-bundle [v3.5.0...v3.5.1](https://github.com/giantswarm/observability-bundle/compare/v3.5.0...v3.5.1)

#### Fixed

- Collect kubelet, API server, controller manager and scheduler metrics when `kube-prometheus-stack` runs outside `kube-system`.
