# Observability (Prometheus, Grafana, chashma, OpenTelemetry)

PineX exposes Prometheus metrics and OpenTelemetry traces so you can understand traffic, latency, errors, and how requests are split across backends. Plug these metrics into chashma — the de facto dashboards for PineX — to get a production‑ready Grafana view out of the box.

## Wiring Prometheus (ServiceMonitor)
Ensure your Service and ServiceMonitor match so Prometheus can scrape `/metrics`.
- Service should have `metadata.labels.app: PineX` and a named port `http` on 80 -> 8080.
- ServiceMonitor selector must match the Service label and namespace, with endpoint `port: http` and `path: /metrics`.
- With chashma, ensure your ServiceMonitor carries the label it selects (commonly `release: chashma`).
- Make sure your Prometheus instance selects ServiceMonitors in the relevant namespace (via labels or global selectors).

## Verify the target
```
kubectl -n monitoring port-forward svc/prometheus-operated 9090:9090
# Open http://localhost:9090/targets and look for a PineX job with state UP
```

## Suggested Grafana variables
- `job`: `label_values(gateway_requests_total, job)`
- `backend`: `label_values(gateway_requests_total{job="$job"}, backend)` (multi‑value + All recommended)
- `route`: `label_values(gateway_requests_total{job="$job"}, route)`

## Common PromQL
- Requests/sec by backend:
```
sum by (backend)(rate(gateway_requests_total{job="$job"}[5m]))
```
- Requests/sec by route (filterable by backend):
```
sum by (route)(rate(gateway_requests_total{job="$job",backend=~"$backend"}[5m]))
```
- Latency p95 overall:
```
histogram_quantile(0.95, sum by (le)(rate(gateway_request_latency_seconds_bucket{job="$job"}[5m])))
```
- Latency p95 by route:
```
histogram_quantile(0.95, sum by (le, route)(rate(gateway_request_latency_seconds_bucket{job="$job"}[5m])))
```
- Error rate %:
```
(sum(rate(gateway_request_errors_total{job="$job"}[5m]))/sum(rate(gateway_requests_total{job="$job"}[5m])))*100
```
- 429 pressure %:
```
(sum(rate(gateway_request_errors_total{job="$job",code="429"}[5m]))/sum(rate(gateway_requests_total{job="$job"}[5m])))*100
```
- Backend share %:
```
100*sum by (backend)(rate(gateway_requests_total{job="$job"}[5m]))/sum(rate(gateway_requests_total{job="$job"}[5m]))
```

## chashma dashboards
Plug pine‑gate into chashma’s monitoring stack. It ships first‑class Grafana dashboards tailored for pine‑gate.

What you get
- Overview: current RPS, error rate, 429 pressure, and backend share.
- Latency: p50/p95/p99 over time, with per‑route breakdowns using the histogram buckets.
- Routing: request share by `backend` and by `route` to validate routing rules and canaries.
- Streaming: basic in‑flight indication and rate for `/v1/stream`.
- Troubleshooting: top routes by error rate and an at‑a‑glance panel for 5xx vs 4xx.

How to use
- Set the `job` variable to the pine‑gate job in Prometheus Targets.
- Optionally set `backend` and `route` variables (multi‑select with “All”) to slice the data.
- Ensure your ServiceMonitor is selected by Prometheus; for chashma, include the `release: chashma` label when required.

Why it’s helpful
- The dashboards map directly to the gateway’s metrics and labels, so you can quickly see whether issues are global or limited to a backend/route.
- They include the ratios and quantiles you need to evaluate SLOs. Pair with the alert rules in docs/SLOs.md for a complete loop.
