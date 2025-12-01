# CLI / TUI (pinexctl)

`pinexctl` is the companion CLI for PineX. Use it to run the gateway locally, check health, print effective config, test routing/backends, view rate limits, and open a simple live dashboard.

## Install
- Build: `make pinexctl`
- Help: `./bin/pinexctl --help`

## Commands

### `serve`
- Synopsis: `pinexctl serve --config <file> [--port --otel-endpoint --rate-rps --burst]`
- Purpose: run the gateway from your terminal using a config file, with optional flag overrides.
- Notes:
  - Environment variables still take precedence over flags; `.env` is auto‑loaded if present.
- Flags:
  - `--config`: path to YAML config (default `./configs/config.example.yaml`)
  - `--port`: override server port (sets `PINEX_SERVER_PORT`)
  - `--otel-endpoint`: OTLP collector endpoint (sets `OTEL_EXPORTER_OTLP_ENDPOINT`)
  - `--rate-rps`, `--burst`: override rate limit settings

### `health`
- Synopsis: `pinexctl health --addr <base-url>`
- Purpose: call `/healthz` and print status; exits non‑zero if not healthy.
- Flags:
  - `--addr`: base address (default `http://localhost:8080`)

### `config-print`
- Synopsis: `pinexctl config-print --config <file>`
- Purpose: print effective configuration (config file merged with env) as JSON.
- Flags:
  - `--config`: path to YAML config (default `./configs/config.example.yaml`)

### `completions`
- Synopsis: `pinexctl completions [bash|zsh|fish|powershell]`
- Purpose: emit a shell completion script to stdout.

### `test-backend`
- Synopsis: `pinexctl test-backend --addr <base-url> --api-key <key> --model <prefix:model> --prompt <text> [--stream]`
- Purpose: send a test prompt through the gateway and verify routing/backends.
- Flags:
  - `--addr`: base address (default `http://localhost:8080`)
  - `--api-key`: required gateway API key
  - `--model`: required model (e.g., `ollama:llama3`, `openai:gpt-4o-mini`)
  - `--prompt`: prompt text (default `hello`)
  - `--stream`: use SSE streaming endpoint (`/v1/stream`) instead of JSON

### `routing print`
- Synopsis: `pinexctl routing print --config <file>`
- Purpose: print configured routing rules and canaries from the YAML+env view.
- Flags:
  - `--config`: path to YAML config (default `./configs/config.example.yaml`)

### `limits get`
- Synopsis: `pinexctl limits get --config <file>`
- Purpose: print current rate limit settings from the YAML+env view.
- Flags:
  - `--config`: path to YAML config (default `./configs/config.example.yaml`)

### `tui`
- Synopsis: `pinexctl tui --addr <base-url>`
- Purpose: open a lightweight live dashboard (totals and QPS by backend). Press `q` to quit.
- Flags:
  - `--addr`: base address (default `http://localhost:8080`)

## Usage examples
- Local run with config + `.env`:
  - `./bin/pinexctl serve --config ./configs/config.example.yaml`
- Health check:
  - `./bin/pinexctl health --addr http://localhost:8080`
- Test Ollama completion:
  - `./bin/pinexctl test-backend --addr http://localhost:8080 --api-key dev-key --model ollama:llama3 --prompt "hello"`
- Stream via OpenAI:
  - `./bin/pinexctl test-backend --addr http://localhost:8080 --api-key dev-key --model openai:gpt-4o-mini --prompt "stream" --stream`

## Tips
- The CLI’s `serve` command sets override environment variables for the running process; it does not modify your shell environment.
- Use `config-print` to confirm that env overrides are being applied as you expect.
- The TUI reads `/metrics` and computes QPS deltas locally; ensure metrics are enabled and reachable.
