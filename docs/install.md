# Install

This guide walks you through installing and running PineX locally, in Docker, and in Kubernetes. It includes prerequisites, verification steps, optional add‑ons, and links to deeper docs.

## Options at a glance
- Local (Go): best for development and quick experiments.
- Docker: containerized run on a single machine.
- Kubernetes (Helm): production‑grade deployment with secure defaults.

## Local (Go)
Requirements
- Go 1.23+

Build and run
```
make build
CONFIG_FILE=./configs/config.example.yaml make run
```

Verify
```
curl -i http://localhost:8080/healthz
curl -s -H 'x-api-key: dev-key' -H 'Content-Type: application/json' \
  -X POST http://localhost:8080/v1/completions -d '{"model":"echo","prompt":"hello"}'
```

Optional: CLI
```
make pinexctl
./bin/pinexctl --help
./bin/pinexctl health --addr http://localhost:8080
```

Enable a backend (example: OpenRouter)
```
PINEX_BACKENDS_OPENROUTER_ENABLED=true \
PINEX_BACKENDS_OPENROUTER_APIKEY=<YOUR_KEY> \
CONFIG_FILE=./configs/config.example.yaml make run
```
See more in docs/backends.md.

## Docker
Use a published image or build locally.

Build and run
```
make docker
docker run --rm -p 8080:8080 -e API_KEY=dev-key theyashdhiman04/pinex:dev
```

Mount a config file (optional)
```
docker run --rm -p 8080:8080 \
  -e API_KEY=dev-key \
  -v $(pwd)/configs/config.example.yaml:/etc/PineX/config.yaml \
  -e CONFIG_FILE=/etc/PineX/config.yaml \
  theyashdhiman04/pinex:dev
```

Enable a backend (example: OpenAI)
```
docker run --rm -p 8080:8080 \
  -e API_KEY=dev-key \
  -e PINEX_BACKENDS_OPENAI_ENABLED=true \
  -e PINEX_BACKENDS_OPENAI_APIKEY=$OPENAI_API_KEY \
  theyashdhiman04/pinex:dev
```

Verify
```
curl -i http://localhost:8080/healthz
```

## Kubernetes (Helm)
Use the bundled Helm chart for a secure, configurable deployment.

Install
```
kubectl create ns PineX || true
helm upgrade --install PineX charts/PineX -n PineX \
  --set auth.apiKey=dev-key
```

Enable common options
```
# Redis-backed rate limit + usage counters
--set redis.enabled=true --set redis.addr=redis-master.default.svc.cluster.local:6379

# OpenTelemetry exporter (OTLP/HTTP by default)
--set otel.enabled=true --set otel.endpoint=otel-collector.monitoring.svc.cluster.local:4318

# Monitoring (ServiceMonitor for Prometheus operators)
--set monitoring.enabled=true
```

Enable backends
```
# Ollama
--set backends.ollama.enabled=true \
--set backends.ollama.host=http://ollama.PineX.svc.cluster.local:11434

# vLLM (OpenAI-compatible)
--set backends.vllm.enabled=true \
--set backends.vllm.baseURL=http://vllm.PineX.svc.cluster.local:8000/v1

# OpenAI
--set backends.openai.enabled=true \
--set backends.openai.apiKey=$OPENAI_API_KEY

# OpenRouter
--set backends.openrouter.enabled=true \
--set backends.openrouter.apiKey=$OPENROUTER_API_KEY

# Anthropic
--set backends.anthropic.enabled=true \
--set backends.anthropic.apiKey=$ANTHROPIC_API_KEY
```

Access locally
```
kubectl -n PineX port-forward deploy/PineX 8080:8080
```

Uninstall / upgrade
```
helm uninstall PineX -n PineX
# Upgrade with new values
helm upgrade PineX charts/PineX -n PineX -f my-values.yaml
```

See more Helm values in charts/PineX/README.md.

## .env usage (local)
Prefer environment variables over hardcoding values. Create a `.env` file in the repo root:
```
PINEX_BACKENDS_OLLAMA_ENABLED=true
PINEX_BACKENDS_OLLAMA_HOST=http://localhost:11434
PINEX_LIMITS_RATE_RPS=5
PINEX_LIMITS_BURST=10
```
Then run locally without prefixing envs:
```
CONFIG_FILE=./configs/config.example.yaml make run
```

## Troubleshooting
- 401 Unauthorized: missing/invalid `x-api-key`. Set `API_KEY` (Docker/K8s) or `auth.api_key` (config).
- 403 Forbidden (usage endpoint): missing/invalid `x-admin-key`. Set `auth.admin_key`.
- 429 Too Many Requests: rate limit exceeded; tune `limits.rate_rps` and `limits.burst`. For multi‑replica clusters, enable Redis.
- No metrics: ensure `/metrics` is reachable and ServiceMonitor wiring is correct (see docs/observability.md).
- No traces: set `OTEL_EXPORTER_OTLP_ENDPOINT` and confirm your collector accepts HTTP 4318 or gRPC 4317 (docs/tracing.md).

## Next steps
- Backends and model prefixes: docs/backends.md
- API reference and OpenAPI schema: docs/api.md, docs/openapi.yaml
- Configuration precedence and keys: docs/configuration.md
- Observability and chashma dashboards: docs/observability.md
- Deploy to Kubernetes: docs/deploy-k8s.md
