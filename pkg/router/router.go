package router

import (
	"math/rand"
	"strings"
	"time"

	"github.com/theyashdhiman04/PineX/pkg/backends"
	banth "github.com/theyashdhiman04/PineX/pkg/backends/anthropic"
	becho "github.com/theyashdhiman04/PineX/pkg/backends/echo"
	bollama "github.com/theyashdhiman04/PineX/pkg/backends/ollama"
	boai "github.com/theyashdhiman04/PineX/pkg/backends/openai"
	bor "github.com/theyashdhiman04/PineX/pkg/backends/openrouter"
	bvllm "github.com/theyashdhiman04/PineX/pkg/backends/vllm"
	"github.com/theyashdhiman04/PineX/pkg/config"
	"github.com/theyashdhiman04/PineX/pkg/resilience"
)

type Router struct {
	defaultBackend string
	rules          []config.RouterRule
	canaries       []config.Canary
	clients        map[string]backends.Client
	rng            *rand.Rand
}

func New(cfg *config.Config) *Router {
	clients := make(map[string]backends.Client)
	if cfg.Backends.Echo.Enabled {
		clients["echo"] = becho.New()
	}
	if cfg.Backends.OpenRouter.Enabled {
		clients["openrouter"] = bor.New(bor.Config{
			APIKey:  cfg.Backends.OpenRouter.APIKey,
			BaseURL: cfg.Backends.OpenRouter.BaseURL,
			Timeout: time.Duration(cfg.Backends.OpenRouter.Timeout) * time.Second,
		})
	}
	if cfg.Backends.Ollama.Enabled {
		clients["ollama"] = bollama.New(bollama.Config{
			Host:    cfg.Backends.Ollama.Host,
			Timeout: time.Duration(cfg.Backends.Ollama.Timeout) * time.Second,
		})
	}
	if cfg.Backends.OpenAI.Enabled {
		clients["openai"] = boai.New(boai.Config{
			APIKey:  cfg.Backends.OpenAI.APIKey,
			BaseURL: cfg.Backends.OpenAI.BaseURL,
			Timeout: time.Duration(cfg.Backends.OpenAI.Timeout) * time.Second,
		})
	}
	if cfg.Backends.VLLM.Enabled {
		clients["vllm"] = bvllm.New(bvllm.Config{
			BaseURL: cfg.Backends.VLLM.BaseURL,
			Timeout: time.Duration(cfg.Backends.VLLM.Timeout) * time.Second,
		})
	}
	if cfg.Backends.Anthropic.Enabled {
		clients["anthropic"] = banth.New(banth.Config{
			APIKey:  cfg.Backends.Anthropic.APIKey,
			BaseURL: cfg.Backends.Anthropic.BaseURL,
			Version: cfg.Backends.Anthropic.Version,
			Timeout: time.Duration(cfg.Backends.Anthropic.Timeout) * time.Second,
		})
	}

	r := &Router{
		defaultBackend: cfg.Router.DefaultBackend,
		rules:          cfg.Router.Rules,
		canaries:       cfg.Router.Canaries,
		clients:        clients,
		rng:            rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	// Wrap clients with resilience if configured
	opts := resilience.Options{
		MaxAttempts:      cfg.Resilience.Retries.MaxAttempts,
		MaxElapsed:       time.Duration(cfg.Resilience.Retries.MaxElapsedMS) * time.Millisecond,
		BreakerEnabled:   cfg.Resilience.Breaker.Enabled,
		FailureThreshold: uint32(cfg.Resilience.Breaker.FailureThreshold),
		ResetTimeout:     time.Duration(cfg.Resilience.Breaker.ResetTimeoutMS) * time.Millisecond,
	}
	if opts.MaxAttempts < 1 && !opts.BreakerEnabled {
		return r
	}
	for name, c := range r.clients {
		r.clients[name] = resilience.Wrap(c, opts)
	}
	return r
}

func (r *Router) Resolve(model string) (string, backends.Client, bool) {
	if name, ok := r.pickCanary(model); ok {
		if c, okc := r.clients[name]; okc {
			return name, c, true
		}
	}
	for _, rule := range r.rules {
		if rule.Model == model {
			c, ok := r.clients[rule.Backend]
			return rule.Backend, c, ok
		}
	}
	if parts := strings.SplitN(model, ":", 2); len(parts) == 2 {
		if c, ok := r.clients[parts[0]]; ok {
			return parts[0], c, true
		}
	}
	if c, ok := r.clients[r.defaultBackend]; ok {
		return r.defaultBackend, c, true
	}
	for name, c := range r.clients {
		return name, c, true
	}
	return "", nil, false
}

func (r *Router) pickCanary(model string) (string, bool) {
	if len(r.canaries) == 0 {
		return "", false
	}
	for _, can := range r.canaries {
		if can.Model != model {
			continue
		}
		total := 0
		type item struct {
			name string
			w    int
		}
		var items []item
		for _, wb := range can.Backends {
			if wb.Weight <= 0 {
				continue
			}
			if _, ok := r.clients[wb.Name]; ok {
				items = append(items, item{wb.Name, wb.Weight})
				total += wb.Weight
			}
		}
		if total == 0 || len(items) == 0 {
			return "", false
		}
		x := r.rng.Intn(total)
		acc := 0
		for _, it := range items {
			acc += it.w
			if x < acc {
				return it.name, true
			}
		}
		return items[len(items)-1].name, true
	}
	return "", false
}
