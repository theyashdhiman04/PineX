# Deploy PineX on Kubernetes

Use the Helm chart for a production-ready deployment with secure defaults, optional ServiceMonitor, HPA, and OpenTelemetry.

## Prerequisites

- Kubernetes cluster (1.24+)
- Helm 3
- (Optional) Prometheus Operator for ServiceMonitor
- (Optional) Redis for shared rate limits and usage

## Install

```bash
kubectl create namespace pinex --dry-run=client -o yaml | kubectl apply -f -
helm upgrade --install pinex charts/pinex -n pinex --set auth.apiKey=dev-key
```

## Port-forward and verify

```bash
kubectl -n pinex port-forward deploy/pinex 8080:8080
curl -i http://localhost:8080/healthz
```

## Configuration

- **API key:** `auth.apiKey` (stored in Secret). Use `auth.adminKey` for the `/v1/usage` admin endpoint.
- **Backends:** Enable in `values.yaml` or via `--set backends.ollama.enabled=true`, etc. Provide API keys via the chart Secret or external secrets.
- **Redis:** Set `redis.enabled=true` and `redis.addr` for shared rate limits and usage across replicas.
- **OpenTelemetry:** Set `otel.enabled=true` and `otel.endpoint` to export traces to your collector.
- **Monitoring:** Set `monitoring.enabled=true` to create a ServiceMonitor for Prometheus.
- **Autoscaling:** Set `autoscaling.enabled=true` and tune `minReplicas` / `maxReplicas` / `targetCPUUtilizationPercentage`.

## Upgrade

```bash
helm upgrade pinex charts/pinex -n pinex -f my-values.yaml
```

## Uninstall

```bash
helm uninstall pinex -n pinex
```

For more options see `charts/pinex/README.md` and `charts/pinex/values.yaml`.
