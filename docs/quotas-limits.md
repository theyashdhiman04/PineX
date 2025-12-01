# Quotas & Limits

What you get:
- Per‑key rate limiting using a token‑bucket algorithm.
- Optional Redis backend for consistent enforcement across replicas.
- Lightweight per‑key usage counters (requests; token counts may be added later).

## Rate limiting model
PineX uses a classic token bucket per API key (identified by `x-api-key`).
- `rate_rps` (RPS): tokens added per second to the bucket.
- `burst`: maximum bucket capacity; the number of requests a client can send in a short burst.
- On each request: if there is at least 1 token, a token is consumed and the request proceeds; otherwise the gateway returns 429 Too Many Requests.

Example
- With `rate_rps=5` and `burst=10`:
  - A client can “burst” up to 10 immediate requests if the bucket is full.
  - Sustained throughput is ~5 requests/second thereafter.

Streaming
- For `GET /v1/stream`, the limiter is checked once at request start; there is no per‑chunk limiting while streaming.

Scope and fairness
- Buckets are per API key. Multiple clients sharing a key will contend for the same bucket.
- All routes under `/v1/*` are subject to the same per‑key limits.

## Backends: in‑memory vs Redis
- In‑memory limiter (default): simple and fast; applies per process (per pod). Requests routed to different pods do not share token state.
- Redis limiter (recommended for prod): a Lua script maintains token buckets centrally for consistent enforcement across replicas. Buckets are auto‑expired to avoid unbounded key growth.

Enable Redis
```
PINEX_REDIS_ENABLED=true
PINEX_REDIS_ADDR=localhost:6379
PINEX_LIMITS_RATE_RPS=5
PINEX_LIMITS_BURST=10
```

## Config examples
Environment
```
PINEX_LIMITS_RATE_RPS=20
PINEX_LIMITS_BURST=40
```

YAML (see configs/config.example.yaml)
```
limits:
  rate_rps: 20
  burst: 40
redis:
  enabled: true
  addr: redis-master.default.svc.cluster.local:6379
```

## Monitoring and tuning
Key metrics (Prometheus)
- Request rate: `gateway_requests_total` (filter by `route`, `backend`)
- 429 errors: `gateway_request_errors_total{code="429"}`
- Latency: `gateway_request_latency_seconds_*`

Tuning tips
- Start with `burst` sized to your expected peak concurrency per key (e.g., typical fan‑out of one user action).
- Set `rate_rps` to your sustainable per‑key budget. Increase gradually while watching error rate and backend capacity.
- If you see frequent 429s during normal use, increase `burst` first (absorbs spikes) before raising `rate_rps`.
- In Redis mode, account for Redis latency; keep the limiter script within ~200ms per call (already bounded in code).

Operations
- Alert on a rising ratio of 429s (see docs/SLOs.md for examples).
- Document exception processes for trusted keys needing higher quotas.

## Usage counters
Usage is tracked per key to support simple reporting and investigations.
- Counters persist in memory by default or in Redis when enabled.
- Retrieve counts via the admin endpoint:
```
GET /v1/usage?key=<api-key>
Header: x-admin-key: <admin>
```

Notes
- Counters currently track request counts. Token usage may be added in the future and will be documented.
