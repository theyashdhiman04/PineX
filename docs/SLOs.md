# Pine Gate SLOs & Alerts (Starter)

Starter objectives and alert suggestions you can tune to your environment.

## Availability
- Target 99.9% monthly availability for the gateway API.

## Latency
- p95 latency for `/v1/completions` under 2s (5‑minute window).
- p99 time‑to‑first‑byte for `/v1/stream` under 1s.

## Error Rate
- Keep error rate below 1% over 5 minutes (exclude 4xx except track 429 separately).

## Rate Limit Pressure
- Keep 429 responses under 5% over 5 minutes (both per key and overall).

## Suggested Alerts (PrometheusRule)
- High latency (p95):
  - expr: `histogram_quantile(0.95, sum(rate(gateway_request_latency_seconds_bucket[5m])) by (le)) > 2`
  - for: 5m
- Elevated error rate:
  - expr: `sum(rate(gateway_request_errors_total[5m])) / sum(rate(gateway_requests_total[5m])) > 0.01`
  - for: 5m
- 429 pressure:
  - expr: `sum(rate(gateway_request_errors_total{code="429"}[5m])) / sum(rate(gateway_requests_total[5m])) > 0.05`
  - for: 5m

## Dashboards
- Group panels by route, method, and backend; add a separate row focused on backend shares.
- Include in‑flight streams, request throughput, and a quick view of 429s.
