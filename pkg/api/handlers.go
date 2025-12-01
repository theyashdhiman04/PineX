package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/theyashdhiman04/PineX/pkg/backends"
	"github.com/theyashdhiman04/PineX/pkg/router"
	"github.com/theyashdhiman04/PineX/pkg/telemetry"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type completionReq struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type completionResp struct {
	Model  string `json:"model"`
	Output string `json:"output"`
}

func HandleCompletions(rt *router.Router, m *telemetry.Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		backendLabel := "none"
		timer := prometheusObserve(m, "/v1/completions", r.Method, backendLabel)
		defer timer(&backendLabel)

		w.Header().Set("Content-Type", "application/json")

		var req completionReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			recordErr(m, "/v1/completions", r.Method, http.StatusBadRequest, backendLabel)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		model := ifEmpty(req.Model, "echo")
		backendName, client, ok := rt.Resolve(model)
		if !ok || client == nil {
			recordErr(m, "/v1/completions", r.Method, http.StatusBadRequest, backendLabel)
			http.Error(w, "unknown model/backend", http.StatusBadRequest)
			return
		}
		backendLabel = backendName

		ctx, span := telemetry.Tracer().Start(r.Context(), "backend.complete", trace.WithAttributes(
			attribute.String("backend", backendLabel),
			attribute.String("model", model),
			attribute.String("route", "/v1/completions"),
		))
		resp, err := client.Complete(ctx, backends.CompletionRequest{Model: model, Prompt: req.Prompt})
		if err != nil {
			span.SetStatus(codes.Error, err.Error())
			span.End()
			recordErr(m, "/v1/completions", r.Method, http.StatusBadGateway, backendLabel)
			http.Error(w, fmt.Sprintf("backend %s error", backendName), http.StatusBadGateway)
			return
		}
		span.End()
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(completionResp{Model: resp.Model, Output: resp.Output})
	}
}

func HandleSSEStream(rt *router.Router, m *telemetry.Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		backendLabel := "none"
		timer := prometheusObserve(m, "/v1/stream", r.Method, backendLabel)
		defer timer(&backendLabel)

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		model := r.URL.Query().Get("model")
		if model == "" {
			model = "echo"
		}
		name, client, ok := rt.Resolve(model)
		if !ok || client == nil {
			recordErr(m, "/v1/stream", r.Method, http.StatusBadRequest, backendLabel)
			http.Error(w, "unknown model/backend", http.StatusBadRequest)
			return
		}
		backendLabel = name
		ctx, span := telemetry.Tracer().Start(r.Context(), "backend.stream", trace.WithAttributes(
			attribute.String("backend", backendLabel),
			attribute.String("model", model),
			attribute.String("route", "/v1/stream"),
		))
		ch, err := client.Stream(ctx, backends.CompletionRequest{Model: model, Prompt: r.URL.Query().Get("prompt")})
		if err != nil {
			span.SetStatus(codes.Error, err.Error())
			span.End()
			recordErr(m, "/v1/stream", r.Method, http.StatusBadGateway, backendLabel)
			http.Error(w, "stream not available", http.StatusBadGateway)
			return
		}
		fl, _ := w.(http.Flusher)
		for {
			select {
			case <-ctx.Done():
				span.End()
				return
			case b, ok := <-ch:
				if !ok {
					span.End()
					return
				}
                if _, err := fmt.Fprintf(w, "data: %s\n\n", string(b)); err != nil {
                    span.End()
                    return
                }
				if fl != nil {
					fl.Flush()
				}
				time.Sleep(50 * time.Millisecond)
			}
		}
	}
}

func prometheusObserve(m *telemetry.Metrics, route, method string, backend string) func(bl *string) {
	start := time.Now()
	return func(bl *string) {
		b := backend
		if bl != nil && *bl != "" {
			b = *bl
		}
		m.ReqTotal.WithLabelValues(route, method, b).Inc()
		m.ReqLatency.WithLabelValues(route, method, b).Observe(time.Since(start).Seconds())
	}
}
func recordErr(m *telemetry.Metrics, route, method string, code int, backend string) {
	m.ReqErrors.WithLabelValues(route, method, fmt.Sprint(code), backend).Inc()
}
func ifEmpty(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
