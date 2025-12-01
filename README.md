# PineX

**One API. Every model.** PineX is an open-source AI gateway that sits in front of your LLMs—local or cloud—and gives you a single HTTP API with auth, rate limits, streaming, and observability.

---

## What PineX does

- **Unified API** — Talk to OpenAI, Anthropic, OpenRouter, Ollama, vLLM, or a built-in echo backend through one stable interface.
- **Model routing** — Use prefixes like `openai:gpt-4o-mini` or `ollama:llama3`. Route by rules or run canary rollouts with weighted backends.
- **Streaming** — SSE streaming from day one so UIs and CLIs stay responsive.
- **Rate limiting & usage** — Per–API-key token buckets (in-memory or Redis) and an admin endpoint to query usage.
- **Observability** — Prometheus metrics and OpenTelemetry traces so you can see latency, errors, and backend split.
- **Resilience** — Retries and optional circuit breaking for backend calls.
- **Kubernetes-ready** — Non-root image, Helm chart, ServiceMonitor, and HPA support.

---

## Quick start

**1. Run the gateway**

```bash
set CONFIG_FILE=./configs/config.example.yaml && go run ./cmd/gateway
```

Or with the CLI:

```bash
make pinexctl
./bin/pinexctl serve --config ./configs/config.example.yaml
```

**2. Check health and hit the echo backend**

```bash
curl -i http://localhost:8080/healthz
curl -s -H "x-api-key: dev-key" -H "Content-Type: application/json" -X POST http://localhost:8080/v1/completions -d "{\"model\":\"echo\",\"prompt\":\"hello\"}"
```

**3. Turn on a real backend (e.g. OpenRouter)**

```bash
set PINEX_BACKENDS_OPENROUTER_ENABLED=true
set PINEX_BACKENDS_OPENROUTER_APIKEY=<YOUR_KEY>
set CONFIG_FILE=./configs/config.example.yaml
go run ./cmd/gateway
```

Then:

```bash
curl -s -H "x-api-key: dev-key" -H "Content-Type: application/json" -X POST http://localhost:8080/v1/completions -d "{\"model\":\"openrouter:mistralai/mistral-7b-instruct:free\",\"prompt\":\"hello\"}"
```

---

## API at a glance

| Endpoint | Description |
|----------|-------------|
| `POST /v1/completions` | JSON `{ model, prompt }` → `{ model, output }` |
| `GET /v1/stream` | SSE stream; `model` and `prompt` as query params |
| `GET /healthz` | Health check |
| `GET /metrics` | Prometheus metrics |
| `GET /v1/usage?key=...` | Usage by API key (requires admin key) |

See `docs/api.md` and `docs/openapi.yaml` for full details.

---

## Configuration

PineX reads defaults, an optional YAML file, and env vars (YAML first, then env wins). All env vars use the `PINEX_` prefix, e.g.:

- `PINEX_SERVER_PORT` — HTTP port (default 8080)
- `PINEX_AUTH_ADMIN_KEY` — Admin key for `/v1/usage`
- `PINEX_BACKENDS_OLLAMA_ENABLED`, `PINEX_BACKENDS_OLLAMA_HOST` — Ollama backend
- `PINEX_LIMITS_RATE_RPS`, `PINEX_LIMITS_BURST` — Rate limit
- `PINEX_REDIS_ENABLED`, `PINEX_REDIS_ADDR` — Redis for shared limits/usage

A `.env` file in the working directory is loaded automatically. Full reference: `docs/configuration.md`.

---

## Backends

Select a backend by prefixing the model name:

| Prefix | Example | Enable with |
|--------|--------|-------------|
| (none) / echo | `echo` | Echo always on |
| ollama | `ollama:llama3` | `PINEX_BACKENDS_OLLAMA_ENABLED=true`, `PINEX_BACKENDS_OLLAMA_HOST` |
| vllm | `vllm:model` | `PINEX_BACKENDS_VLLM_ENABLED=true`, `PINEX_BACKENDS_VLLM_BASE_URL` |
| openai | `openai:gpt-4o-mini` | `PINEX_BACKENDS_OPENAI_ENABLED=true`, `PINEX_BACKENDS_OPENAI_APIKEY` |
| openrouter | `openrouter:...` | `PINEX_BACKENDS_OPENROUTER_ENABLED=true`, `PINEX_BACKENDS_OPENROUTER_APIKEY` |
| anthropic | `anthropic:claude-...` | `PINEX_BACKENDS_ANTHROPIC_ENABLED=true`, `PINEX_BACKENDS_ANTHROPIC_APIKEY` |

More in `docs/backends.md`.

---

## Kubernetes

```bash
helm install pinex charts/pinex --set auth.apiKey=dev-key
kubectl port-forward deploy/pinex 8080:8080
```

See `docs/deploy-k8s.md` and `charts/pinex/README.md` for options.

---

## CLI (pinexctl)

`pinexctl` can run the server, check health, print config, test backends, and open a small TUI dashboard:

```bash
make pinexctl
./bin/pinexctl --help
./bin/pinexctl health --addr http://localhost:8080
./bin/pinexctl serve --config ./configs/config.example.yaml
./bin/pinexctl test-backend --addr http://localhost:8080 --api-key dev-key --model ollama:llama3 --prompt "hi"
./bin/pinexctl tui --addr http://localhost:8080
```

Details: `docs/cli.md`.

---

## Docs

- [API](docs/api.md) · [OpenAPI spec](docs/openapi.yaml)
- [Configuration](docs/configuration.md) · [Backends](docs/backends.md)
- [Observability & tracing](docs/observability.md) · [Tracing](docs/tracing.md)
- [Quotas & limits](docs/quotas-limits.md) · [Security](docs/security.md)
- [Deploy on K8s](docs/deploy-k8s.md) · [CLI](docs/cli.md)

---

## License

MIT. See [LICENSE](LICENSE).

**Author:** theyashdhiman04 · [GitHub](https://github.com/theyashdhiman04/PineX)
