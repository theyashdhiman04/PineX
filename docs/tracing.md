# Tracing

pinex emits OpenTelemetry spans to trace each request through the gateway and the selected backend logic. This helps pinpoint slow routes, failing backends, and where time is spent.

## Configure the exporter
- Environment variables:
```
OTEL_EXPORTER_OTLP_ENDPOINT=localhost:4318       # host:port of your collector
# Optional: OTEL_EXPORTER_OTLP_PROTOCOL=grpc      # default is http
```
- Local Jaeger (all in one):
```
docker run --rm -p 16686:16686 -p 4318:4318 -e COLLECTOR_OTLP_ENABLED=true jaegertracing/all-in-one:1.57
```
- Start the gateway and send a few requests; open http://localhost:16686 and search for service `pinex`.

## Service and resources
- Service name: `pinex`
- Resource attributes include `service.version` sourced from `APP_VERSION` (set by the server at startup).

## Span hierarchy
The gateway uses an instrumented HTTP handler and creates explicit child spans around backend work.

- Entry span (server): `gateway-http`
  - Created by `otelhttp.NewHandler` wrapping the router.
  - Includes standard HTTP attributes such as method, target/path, status code, and duration.

- Child spans (backend work):
  - `backend.complete` — synchronous completions (`POST /v1/completions`).
  - `backend.stream` — streaming responses (`GET /v1/stream`), spans last for the duration of the stream.

### Span tree (typical request)
```
gateway-http [route=/v1/completions, http.method=POST, http.status_code=200]
└─ backend.complete [backend=openai, model=openai:gpt-4o-mini, route=/v1/completions]
```

### Streaming example
```
gateway-http [route=/v1/stream, http.method=GET, http.status_code=200]
└─ backend.stream [backend=ollama, model=ollama:llama3, route=/v1/stream]
```

## Attributes and errors
- Child spans carry attributes:
  - `backend`: which backend handled the request (e.g., `openai`, `ollama`).
  - `model`: the model identifier passed by the client (e.g., `openai:gpt-4o-mini`).
  - `route`: the gateway route (e.g., `/v1/completions`).
- On backend errors (timeouts, bad gateway), the child span status is set to Error with the message; the entry span still reflects the HTTP status code.

## Sampling and exporters
- By default, spans are created in‑process. If `OTEL_EXPORTER_OTLP_ENDPOINT` is set, a batch span processor exports to the collector using HTTP or gRPC.
- Adjust sampling at the collector level (recommended) or by modifying the tracer provider if you need head sampling in the app.

## Troubleshooting
- No spans in Jaeger:
  - Verify `OTEL_EXPORTER_OTLP_ENDPOINT` and protocol match the collector inputs (HTTP 4318 vs gRPC 4317).
  - Ensure network/firewall allows traffic between the gateway and collector.
  - Confirm the service name filter is `pinex` in the tracing UI.
- Spans appear without HTTP attributes:
  - Make sure you’re looking at the `gateway-http` entry span. The child spans focus on backend work and carry custom attributes.
- Streaming traces end too soon:
  - The `backend.stream` span closes when the stream channel closes. If streams are short, confirm the backend supports streaming and the client keeps the connection open.

## Related
- Prometheus metrics and dashboards: docs/observability.md
- Kubernetes deployment and OTEL flags: docs/deploy-k8s.md
