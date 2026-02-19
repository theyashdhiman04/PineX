# PineX

**One API. Every model.** PineX is an open-source AI gateway that sits in front of your LLMs—local or cloud—and gives you a single HTTP API with auth, rate limits, streaming, and observability.

---

## Features

- **Unified API** — Interface with OpenAI, Anthropic, OpenRouter, Ollama, vLLM, and more through a single standard.
- **Model Routing** — Dynamic routing based on rules, prefixes (e.g., `openai:gpt-4o`), or weighted canary deployments.
- **High Performance** — Native SSE streaming support for responsive UIs and robust concurrent handling.
- **Security & Control** — Integrated key-based authentication and granular rate limiting (in-memory or Redis).
- **Observability** — Comprehensive Prometheus metrics and OpenTelemetry tracing for full system visibility.
- **Resilience** — Built-in retries, circuit breakers, and failover mechanisms.
- **Cloud Native** — Ready for Kubernetes with Helm charts, non-root images, and scaling support.

---

## Quick Start

### 1. Run the Gateway

```bash
set CONFIG_FILE=./configs/config.example.yaml && go run ./cmd/gateway
```

Or using the CLI:

```bash
make pinexctl
./bin/pinexctl serve --config ./configs/config.example.yaml
```

### 2. Verify Operation

Check health and test the echo backend:

```bash
curl -i http://localhost:8080/healthz

curl -s -H "x-api-key: dev-key" -H "Content-Type: application/json" \
  -X POST http://localhost:8080/v1/completions \
  -d "{\"model\":\"echo\",\"prompt\":\"hello\"}"
```

### 3. Add Backends

Enable providers via environment variables:

```bash
set PINEX_BACKENDS_OPENROUTER_ENABLED=true
set PINEX_BACKENDS_OPENROUTER_APIKEY=<YOUR_KEY>
go run ./cmd/gateway
```

## API Overview

| Endpoint | Description |
|----------|-------------|
| `POST /v1/completions` | Standard completion interface. |
| `GET /v1/stream` | Server-Sent Events (SSE) stream. |
| `GET /healthz` | Service health status. |
| `GET /metrics` | Prometheus metrics endpoint. |
| `GET /v1/usage` | Usage tracking (Admin only). |

For detailed documentation, see [API Documentation](docs/api.md).

## Configuration

Configuration is handled via YAML files or environment variables (prefixed with `PINEX_`).

- `PINEX_SERVER_PORT`: Service port (default: 8080)
- `PINEX_AUTH_ADMIN_KEY`: Administrative access key
- `PINEX_LIMITS_RATE_RPS`: Requests per second limit

See [Configuration Guide](docs/configuration.md) for a complete reference.

## Kubernetes Deployment

```bash
helm install pinex charts/pinex --set auth.apiKey=dev-key
```

Refer to [Kubernetes Deployment](docs/deploy-k8s.md) for advanced setups.

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE) for details.

## Author

**Yash Dhiman**
[GitHub Profile](https://github.com/theyashdhiman04)
