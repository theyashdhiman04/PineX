# Extending: Add a Backend

PineX lets you plug in new LLM providers behind a small, stable interface. This guide walks you through the contract, wiring, configuration, and testing patterns to add a backend cleanly.

## Contract
Backends implement a minimal interface (see `pkg/backends/types.go`).
- `Complete(ctx, req) (CompletionResponse, error)` — one‑shot completion
- `Stream(ctx, req) (<-chan []byte, error)` — streaming chunks over a channel; close when done or on error

Types (reference)
```
type CompletionRequest struct { Model, Prompt string }
type CompletionResponse struct { Model, Output string }
type Client interface {
  Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error)
  Stream(ctx context.Context, req CompletionRequest) (<-chan []byte, error)
}
```

Model prefix
- Users select your backend with a model prefix: `yourprefix:<model>` (e.g., `openai:gpt-4o-mini`). Choose a short, lowercase name.

## Implementation steps
1) Create a package `pkg/backends/<name>` with a `Config` and `New(Config) backends.Client` constructor.
2) Build an HTTP client with a per‑request timeout; honor `ctx` cancellation.
3) Implement `Complete`:
   - Map `CompletionRequest` to your provider’s request format.
   - Send the request with context; map non‑2xx to errors.
   - Parse the response and fill `CompletionResponse{ Model: req.Model, Output: ... }`.
4) Implement `Stream`:
   - Create a buffered channel (e.g., `make(chan []byte, 8)`).
   - Start a goroutine to read chunks/events and send `[]byte` payloads.
   - Respect `ctx.Done()`; close the channel on completion or error.
   - Do not block the sender indefinitely; check context regularly.
5) Security & hygiene:
   - Do not log API keys or sensitive payloads.
   - Validate/derive `BaseURL` safely; avoid SSRF if any dynamic inputs are allowed.

## Configuration wiring
Update `pkg/config/config.go` to add your backend config (struct, defaults, env mapping). Patterns exist for OpenAI, OpenRouter, etc.
- Add a struct under `BackendsConfig` (e.g., `MyBackend struct { Enabled bool; APIKey string; BaseURL string; Timeout int }`).
- Register defaults via `v.SetDefault("backends.<name>.*", ...)`.
- viper env mapping is already configured (`PINEX_BACKENDS_<NAME>_...`).

YAML example
```
backends:
  <name>:
    enabled: true
    base_url: https://api.example.com/v1
    api_key: $YOUR_KEY
    timeout_seconds: 15
```

## Router registration
Register your client in `pkg/router/router.go` inside `New(cfg *config.Config)` when enabled.
```
if cfg.Backends.<Name>.Enabled {
  clients["<name>"] = mypkg.New(mypkg.Config{ /* from cfg */ })
}
```
Resolution rules already understand prefixes like `<name>:model` and explicit routing rules/canaries.

## Resilience & timeouts
- Router wraps clients with retries and a circuit breaker when configured (`cfg.Resilience.*`). No code changes required in your backend to benefit.
- Still set reasonable per‑request timeouts in your HTTP client to avoid hung requests.
- Respect context cancellation in both `Complete` and `Stream`.

## Testing
Unit tests
- For HTTP providers, use `httptest.Server` to simulate provider responses and errors/timeouts.
- Validate both `Complete` and `Stream` happy paths and failures (4xx/5xx, timeouts, malformed JSON).
- See `pkg/backends/echo/echo_test.go` for testing patterns.

Integration tests
- Add a minimal test hitting the router with your prefix to ensure resolution is correct.

Streaming tests
- Use a short‑lived test stream that sends a few chunks then closes; assert order and closure.

## Error handling
- Map provider error codes to Go `error`s; return context errors when timeouts/cancellations occur.
- Let the HTTP handler decide the final status code. The gateway maps backend failures to 502.

## Example skeleton
Implementation package layout
```
pkg/backends/<name>/
  <name>.go
```

Minimal constructor and methods
```
type Config struct { APIKey, BaseURL string; Timeout time.Duration }
type client struct { http *http.Client; cfg Config }

func New(cfg Config) backends.Client {
  if cfg.Timeout == 0 { cfg.Timeout = 15 * time.Second }
  return &client{ http: &http.Client{ Timeout: cfg.Timeout }, cfg: cfg }
}

func (c *client) Complete(ctx context.Context, req backends.CompletionRequest) (backends.CompletionResponse, error) {
  // Build request to c.cfg.BaseURL using c.cfg.APIKey, honor ctx
  // Parse provider response => output string
  return backends.CompletionResponse{ Model: req.Model, Output: output }, nil
}

func (c *client) Stream(ctx context.Context, req backends.CompletionRequest) (<-chan []byte, error) {
  ch := make(chan []byte, 8)
  go func() {
    defer close(ch)
    // connect to provider stream; read chunks; select on ctx.Done()
    // ch <- chunk
  }()
  return ch, nil
}
```
