# API Reference

Use this guide to call PineX's HTTP API, authenticate requests, stream results, and handle errors. Each section includes examples and status codes.

## Authentication & headers
- `x-api-key: <key>` is required for protected endpoints under `/v1/*` (completions and streaming).
- `x-admin-key: <key>` is required for `/v1/usage` (admin).
- `Content-Type: application/json` is required when posting JSON bodies.

Notes
- TLS termination is typically handled by your ingress or proxy. The gateway itself listens on HTTP.
- CORS is not configured by the gateway; configure at your ingress if you need browser access.

## Health
- `GET /healthz`
  - 200 OK with body `ok` when healthy.

## Metrics
- `GET /metrics`
  - Prometheus metrics in text exposition format.
  - Intended for internal scraping; avoid exposing externally.

## Text completions
- `POST /v1/completions`
  - Headers: `x-api-key`, `Content-Type: application/json`
  - Request body
    - `model` (string) — backend‑qualified model (e.g., `echo`, `ollama:llama3`, `openai:gpt-4o-mini`). Defaults to `echo` if omitted.
    - `prompt` (string) — input text.
  - Response body
    - `model` (string)
    - `output` (string)
  - Status codes
    - 200 OK — success
    - 400 Bad Request — invalid JSON or unknown model/backend
    - 401 Unauthorized — missing/invalid `x-api-key`
    - 429 Too Many Requests — per‑key rate limit exceeded
    - 502 Bad Gateway — backend error/timeout
  - Example
    ```bash
    curl -s -H 'x-api-key: dev-key' -H 'Content-Type: application/json' \
      -X POST http://localhost:8080/v1/completions \
      -d '{"model":"echo","prompt":"hello"}'
    ```

## Streaming (SSE)
- `GET /v1/stream?model=<model>&prompt=<text>`
  - Headers: `x-api-key`
  - Response type: `text/event-stream` (Server‑Sent Events)
  - Event format: lines prefixed with `data: ` containing partial output chunks, separated by blank lines. Connection closes when complete.
  - Heartbeats: not emitted; each `data:` line carries content.
  - Status codes: same as `/v1/completions` (401, 429, 502 on errors).
  - Examples
    - curl
      ```bash
      curl -N -H 'x-api-key: dev-key' \
        'http://localhost:8080/v1/stream?model=echo&prompt=hello'
      ```
    - Minimal client logic (pseudocode)
      ```text
      open GET /v1/stream with x-api-key
      for each line:
        if line starts with "data: ": append the chunk
        if connection closes: done
      ```

## Admin usage
- `GET /v1/usage?key=<api-key>`
  - Headers: `x-admin-key`
  - Response JSON: usage object for the specified API key (e.g., request counters).
  - Status codes
    - 200 OK — success
    - 400 Bad Request — missing `key` query param
    - 403 Forbidden — missing/invalid `x-admin-key`
    - 500 Internal Server Error — store error

## Errors & rate limits
- Errors are returned with an HTTP status and a plain‑text body (e.g., `unauthorized`, `rate limited`, `unknown model/backend`).
- Rate limit headers are not emitted today. On 429, back off and retry with jitter.
- Typical causes
  - 401: missing or wrong `x-api-key`
  - 429: per‑key token bucket empty (see `docs/quotas-limits.md`)
  - 502: backend timed out or returned an error

## Models and routing
- Backends are selected by prefixing the `model` with a backend name (e.g., `openai:gpt-4o-mini`, `ollama:llama3`).
- If no prefix is provided, routing rules and defaults determine the backend. See `docs/backends.md` and `docs/configuration.md` (router rules/canaries).

## Examples by backend
- Echo (no external calls)
  ```bash
  curl -s -H 'x-api-key: dev-key' -H 'Content-Type: application/json' \
    -X POST localhost:8080/v1/completions -d '{"model":"echo","prompt":"hi"}'
  ```
- Ollama
  ```bash
  curl -s -H 'x-api-key: dev-key' -H 'Content-Type: application/json' \
    -X POST localhost:8080/v1/completions -d '{"model":"ollama:llama3","prompt":"hi"}'
  ```
- OpenAI
  ```bash
  curl -s -H 'x-api-key: dev-key' -H 'Content-Type: application/json' \
    -X POST localhost:8080/v1/completions -d '{"model":"openai:gpt-4o-mini","prompt":"hi"}'
  ```
