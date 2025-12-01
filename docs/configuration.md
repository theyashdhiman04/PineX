# Configuration Reference

PineX reads configuration from sensible defaults, an optional YAML file, and environment variables. The final config is computed in this order:
- Environment variables (including values from `.env`)
- Config file (YAML)
- Built‑in defaults

Environment variable names use the `PINEX_` prefix and map from YAML keys by replacing dots with underscores.

## Common variables
- `CONFIG_FILE`: path to the YAML config file
- `API_KEY`: gateway API key for `/v1/*`
- `PINEX_AUTH_ADMIN_KEY`: admin key for `/v1/usage`
- `PINEX_SERVER_PORT`: HTTP port (default 8080)

## Backends
- Ollama
  - `PINEX_BACKENDS_OLLAMA_ENABLED` (true/false)
  - `PINEX_BACKENDS_OLLAMA_HOST` (e.g., http://localhost:11434)
  - `PINEX_BACKENDS_OLLAMA_TIMEOUT_SECONDS`
- vLLM (OpenAI‑compatible)
  - `PINEX_BACKENDS_VLLM_ENABLED`
  - `PINEX_BACKENDS_VLLM_BASE_URL`
  - `PINEX_BACKENDS_VLLM_TIMEOUT_SECONDS`
- OpenAI
  - `PINEX_BACKENDS_OPENAI_ENABLED`
  - `PINEX_BACKENDS_OPENAI_APIKEY`
  - `PINEX_BACKENDS_OPENAI_BASE_URL`
  - `PINEX_BACKENDS_OPENAI_TIMEOUT_SECONDS`
- OpenRouter
  - `PINEX_BACKENDS_OPENROUTER_ENABLED`
  - `PINEX_BACKENDS_OPENROUTER_APIKEY`
  - `PINEX_BACKENDS_OPENROUTER_BASE_URL`
  - `PINEX_BACKENDS_OPENROUTER_TIMEOUT_SECONDS`
- Anthropic
  - `PINEX_BACKENDS_ANTHROPIC_ENABLED`
  - `PINEX_BACKENDS_ANTHROPIC_APIKEY`
  - `PINEX_BACKENDS_ANTHROPIC_BASE_URL`
  - `PINEX_BACKENDS_ANTHROPIC_VERSION`
  - `PINEX_BACKENDS_ANTHROPIC_TIMEOUT_SECONDS`

## Router
Control which backend handles a model by default, define explicit rules, or split traffic safely with canaries.
- YAML fields: `router.default_backend`, `router.rules[]`, `router.canaries[]`

## Limits
Apply per‑key throttling to curb abuse and protect dependent backends.
- `PINEX_LIMITS_RATE_RPS`, `PINEX_LIMITS_BURST`

## Redis
Enable Redis for shared rate limiting and persistent usage counters across replicas.
- `PINEX_REDIS_ENABLED`
- `PINEX_REDIS_ADDR`, `PINEX_REDIS_DB`, `PINEX_REDIS_PASSWORD`, `PINEX_REDIS_TLS`

## Resilience
Smooth over transient backend failures with retries and circuit breaking.
- `PINEX_RESILIENCE_RETRIES_MAX_ATTEMPTS`
- `PINEX_RESILIENCE_RETRIES_MAX_ELAPSED_MS`
- `PINEX_RESILIENCE_BREAKER_ENABLED`
- `PINEX_RESILIENCE_BREAKER_FAILURE_THRESHOLD`
- `PINEX_RESILIENCE_BREAKER_RESET_TIMEOUT_MS`

## Tracing
Ship traces to an OpenTelemetry Collector.
- `OTEL_EXPORTER_OTLP_ENDPOINT` (host:port)
- `OTEL_EXPORTER_OTLP_PROTOCOL` (http|grpc; default http)

See `configs/config.example.yaml` for YAML structure and defaults.
