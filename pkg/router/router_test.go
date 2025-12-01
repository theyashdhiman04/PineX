package router

import (
	"math/rand"
	"testing"

	"github.com/theyashdhiman04/PineX/pkg/config"
)

func TestRouter_DefaultBackendFallback(t *testing.T) {
	cfg := &config.Config{
		Backends: config.BackendsConfig{
			Echo: config.EchoBackend{Enabled: true},
		},
		Router: config.RouterConfig{DefaultBackend: "echo"},
	}
	r := New(cfg)
	name, client, ok := r.Resolve("some-unknown-model")
	if !ok || client == nil || name != "echo" {
		t.Fatalf("expected fallback to echo, got name=%q ok=%v clientNil=%v", name, ok, client == nil)
	}
}

func TestRouter_RuleMatchOpenRouter(t *testing.T) {
	cfg := &config.Config{
		Backends: config.BackendsConfig{
			Echo:       config.EchoBackend{Enabled: true},
			OpenRouter: config.OpenRouterBackend{Enabled: true, BaseURL: "https://openrouter.ai/api/v1"},
		},
		Router: config.RouterConfig{
			DefaultBackend: "echo",
			Rules:          []config.RouterRule{{Model: "openrouter:mistral", Backend: "openrouter"}},
		},
	}
	r := New(cfg)
	name, client, ok := r.Resolve("openrouter:mistral")
	if !ok || client == nil || name != "openrouter" {
		t.Fatalf("expected rule to pick openrouter, got name=%q ok=%v clientNil=%v", name, ok, client == nil)
	}
}

func TestRouter_PrefixMatch(t *testing.T) {
	cfg := &config.Config{
		Backends: config.BackendsConfig{
			OpenRouter: config.OpenRouterBackend{Enabled: true, BaseURL: "https://openrouter.ai/api/v1"},
		},
		Router: config.RouterConfig{DefaultBackend: "echo"},
	}
	r := New(cfg)
	name, client, ok := r.Resolve("openrouter:any")
	if !ok || client == nil || name != "openrouter" {
		t.Fatalf("expected prefix to pick openrouter, got name=%q ok=%v clientNil=%v", name, ok, client == nil)
	}
}

func TestRouter_NoClients(t *testing.T) {
	cfg := &config.Config{}
	r := New(cfg)
	name, client, ok := r.Resolve("anything")
	if ok || client != nil || name != "" {
		t.Fatalf("expected no resolution when no clients configured, got name=%q ok=%v clientNil=%v", name, ok, client == nil)
	}
}

func TestRouter_CanarySkipsDisabled(t *testing.T) {
	cfg := &config.Config{
		Backends: config.BackendsConfig{
			Echo:       config.EchoBackend{Enabled: true},
			OpenRouter: config.OpenRouterBackend{Enabled: false},
		},
		Router: config.RouterConfig{
			DefaultBackend: "echo",
			Canaries: []config.Canary{{
				Model:    "foo",
				Backends: []config.WeightedBackend{{Name: "openrouter", Weight: 100}, {Name: "echo", Weight: 1}},
			}},
		},
	}
	r := New(cfg)
	// force deterministic rng
	r.rng = rand.New(rand.NewSource(1))
	name, client, ok := r.Resolve("foo")
	if !ok || client == nil || name != "echo" {
		t.Fatalf("expected canary to select enabled echo, got name=%q ok=%v nil=%v", name, ok, client == nil)
	}
}
