# Performance

We can also benchmark PineX, interpret the metrics, and tune for higher throughput and lower latency.

## Test methodology
- Define goals: steady-state throughput (RPS), burst absorption (spikes), tail latency (p95/p99), and error budget.
- Separate gateway overhead from backend latency:
  - Use `model=echo` to measure pure gateway cost.
  - Use a real backend (Ollama/vLLM/OpenAI/etc.) to measure end-to-end performance.
- Keep workloads consistent: fixed prompt sizes, fixed routing, and stable network conditions.
- Warm up before measuring: run 15–30s of traffic to fill caches, then record.
- Run multiple trials and report medians with p95/p99.

## Baseline checklist
- Hardware: record CPU model/cores, RAM, and NIC.
- Runtime: Go version, OS kernel, Docker/Container runtime.
- Configuration: rate limits, retries/breaker, backend timeouts, OTLP export on/off, Prometheus scrape interval.

## Load tools
- vegeta (simple, CLI) or k6 (scriptable) for HTTP load.

vegeta example for `/v1/completions`
```bash
# body.json: {"model":"echo","prompt":"hello"}
echo "POST http://localhost:8080/v1/completions\nContent-Type: application/json\nx-api-key: dev-key\n@body.json" \
| vegeta attack -duration=60s -rate=200 \
| tee results.bin \
| vegeta report

# Optional histogram
vegeta report -type='hist[0,50ms,100ms,200ms,400ms,800ms,1600ms]' < results.bin
```

k6 example (JS file) for `/v1/completions`
```js
// k6 run script.js
import http from 'k6/http';
import { sleep } from 'k6';

export const options = {
  vus: 50, duration: '1m', thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<400'],
  }
};

export default function () {
  const url = 'http://localhost:8080/v1/completions';
  const payload = JSON.stringify({ model: 'echo', prompt: 'hello' });
  const params = { headers: { 'x-api-key': 'dev-key', 'Content-Type': 'application/json' } };
  http.post(url, payload, params);
  sleep(0.1);
}
```

Streaming (`/v1/stream`)
- Load tools vary in SSE support. For quick checks, run multiple `curl -N` clients concurrently and measure time-to-first-byte (TTFB) and total duration. Use tracing to inspect `backend.stream` spans.

## Metrics to watch
- Throughput: `rate(gateway_requests_total[5m])` — slice by `backend` and `route`.
- Latency: `gateway_request_latency_seconds_bucket` — compute p95/p99 overall and by route.
- Errors: `gateway_request_errors_total` — overall and 429 fraction.
- Backend share: percentage of requests by backend to validate routing and canaries.

## Tuning levers
- Rate limits and burst: see `docs/quotas-limits.md` — size `burst` to absorb normal spikes; raise `rate_rps` cautiously.
- Retries and breaker: enable for flaky backends to reduce user-visible failures; avoid amplifying load during incidents.
- Backend timeouts: set realistic timeouts per backend to avoid long tail requests.
- OTLP exporter: disable during raw overhead tests (unset `OTEL_EXPORTER_OTLP_ENDPOINT`) or keep enabled with batch exporting. Ensure collector is close (low RTT).
- Prometheus: avoid overly aggressive scrape intervals; 15s is usually fine.
- CPU and GC: the gateway is lightweight; if CPU saturates, scale replicas. For high allocation profiles, consider reducing logging verbosity during tests.

## Sizing and scaling
- Vertical: start with 100–500m CPU and 128–512Mi memory per pod (matches chart defaults). Increase if CPU hits >70% or memory is constrained.
- Horizontal: add replicas and enable HPA. For request-driven scaling, use `prometheus-adapter` with external metrics based on RPS.
- Redis: co-locate in the same zone/VPC; monitor Redis latency. Connection pooling is handled by the client; size Redis CPU/IOPS for expected QPS.

## Interpreting results
- If echo latency is low but real backends are slow, the bottleneck is the model provider. Tune backend timeouts/retries and consider canarying alternatives.
- If both echo and backend latencies spike under load, scale gateway replicas and check ingress proxy limits (keep-alive, worker connections).
- High 429s at steady load imply quotas too tight; increase `burst` first, then `rate_rps`.

## Reporting
- Include hardware, configuration, workloads, and key graphs (RPS, p95, error rate). Note whether OTLP and Prometheus were enabled during the test.
