package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/theyashdhiman04/PineX/pkg/api"
	"github.com/theyashdhiman04/PineX/pkg/config"
	"github.com/theyashdhiman04/PineX/pkg/middlewares"
	"github.com/theyashdhiman04/PineX/pkg/ratelimit"
	"github.com/theyashdhiman04/PineX/pkg/router"
	"github.com/theyashdhiman04/PineX/pkg/telemetry"
	"github.com/theyashdhiman04/PineX/pkg/usage"
	"github.com/redis/go-redis/v9"
	gotenv "github.com/subosito/gotenv"
)

var version = "dev"

func main() {
	_ = gotenv.Load()
	cfgFile := envOr("CONFIG_FILE", "./configs/config.example.yaml")

    logger := telemetry.NewLogger()
    defer func() { _ = logger.Sync() }()
	_ = os.Setenv("APP_VERSION", version)
	tp := telemetry.InitTracing("go-ai-gateway")
	defer func() { _ = tp.Shutdown(context.Background()) }()
	metrics := telemetry.InitMetrics()

	cfg, err := config.Load(cfgFile)
	if err != nil {
		logger.Fatal("failed to load config", telemetry.Field("err", err))
	}

	r := chi.NewRouter()
	r.Use(middlewares.Recoverer(logger))
	r.Use(middlewares.RequestLogger(logger))
	r.Route("/", func(r chi.Router) {
		r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
		})
		r.Handle("/metrics", promhttp.Handler())
	})

	rt := router.New(cfg)
	rate := float64(cfg.Limits.RateRPS)
	if rate == 0 {
		rate = floatFromEnv("RATE_RPS", 5)
	}
	burst := cfg.Limits.Burst
	if burst == 0 {
		burst = int(floatFromEnv("RATE_BURST", 10))
	}

	var limiter ratelimit.Limiter
	var store usage.Store
	if cfg.Redis.Enabled {
		rdb := newRedisClient(cfg)
		limiter = ratelimit.NewRedisLimiter(rdb, rate, burst, "rl:")
		store = usage.NewRedisStore(rdb, "usage:")
	} else {
		limiter = ratelimit.New(rate, burst)
		store = usage.NewMemStore()
	}
	r.Group(func(priv chi.Router) {
		priv.Use(middlewares.APIKeyAuth(cfg.Auth.APIKey))
		priv.Use(middlewares.RateLimit(limiter, metrics))
		priv.Use(middlewares.UsageCount(store))
		priv.Post("/v1/completions", api.HandleCompletions(rt, metrics))
		priv.Get("/v1/stream", api.HandleSSEStream(rt, metrics))
	})

	r.Get("/v1/usage", api.HandleUsage(store, cfg.Auth.AdminKey))

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      otelhttp.NewHandler(r, "gateway-http"),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  90 * time.Second,
	}
	logger.Info("starting gateway", telemetry.Field("addr", addr), telemetry.Field("cfg", cfgFile), telemetry.Field("version", version))
	log.Fatal(srv.ListenAndServe())
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func floatFromEnv(k string, def float64) float64 {
	if s := os.Getenv(k); s != "" {
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			return v
		}
	}
	return def
}

func newRedisClient(cfg *config.Config) *redis.Client {
	opts := &redis.Options{
		Addr:     cfg.Redis.Addr,
		DB:       cfg.Redis.DB,
		Password: cfg.Redis.Password,
	}
	if cfg.Redis.TLS {
		opts.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	return redis.NewClient(opts)
}
