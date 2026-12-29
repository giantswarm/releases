**Workload cluster release v35.4.1 for CAPA is available**.

This release restores control-plane metrics (API server, kubelet, kube-controller-manager and kube-scheduler) on workload clusters that run kube-prometheus-stack outside the `kube-system` namespace. Prometheus and Alertmanager still do not start on clusters where they are enabled; release v36.2.1 and later fix that, but no v36 or v37 release has the control-plane metrics fix yet.

Further details can be found in the [release notes](https://docs.giantswarm.io/changes/workload-cluster-releases-capa/releases/aws-35.4.1).
