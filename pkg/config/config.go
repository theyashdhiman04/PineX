package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type ServerConfig struct {
	Port int `mapstructure:"port"`
}

type AuthConfig struct {
	APIKey   string `mapstructure:"api_key"`
	AdminKey string `mapstructure:"admin_key"`
}

type Config struct {
	Server     ServerConfig     `mapstructure:"server"`
	Auth       AuthConfig       `mapstructure:"auth"`
	Backends   BackendsConfig   `mapstructure:"backends"`
	Router     RouterConfig     `mapstructure:"router"`
	Redis      RedisConfig      `mapstructure:"redis"`
	Limits     LimitsConfig     `mapstructure:"limits"`
	Resilience ResilienceConfig `mapstructure:"resilience"`
}

type EchoBackend struct {
	Enabled bool `mapstructure:"enabled"`
}

type OpenRouterBackend struct {
	Enabled bool   `mapstructure:"enabled"`
	APIKey  string `mapstructure:"api_key"`
	BaseURL string `mapstructure:"base_url"`
	Timeout int    `mapstructure:"timeout_seconds"`
}

type OllamaBackend struct {
	Enabled bool   `mapstructure:"enabled"`
	Host    string `mapstructure:"host"`
	Timeout int    `mapstructure:"timeout_seconds"`
}

type OpenAIBackend struct {
	Enabled bool   `mapstructure:"enabled"`
	APIKey  string `mapstructure:"api_key"`
	BaseURL string `mapstructure:"base_url"`
	Timeout int    `mapstructure:"timeout_seconds"`
}

type VLLMBackend struct {
	Enabled bool   `mapstructure:"enabled"`
	BaseURL string `mapstructure:"base_url"`
	Timeout int    `mapstructure:"timeout_seconds"`
}

type AnthropicBackend struct {
	Enabled bool   `mapstructure:"enabled"`
	APIKey  string `mapstructure:"api_key"`
	BaseURL string `mapstructure:"base_url"`
	Version string `mapstructure:"version"`
	Timeout int    `mapstructure:"timeout_seconds"`
}

type BackendsConfig struct {
	Echo       EchoBackend       `mapstructure:"echo"`
	OpenRouter OpenRouterBackend `mapstructure:"openrouter"`
	Ollama     OllamaBackend     `mapstructure:"ollama"`
	OpenAI     OpenAIBackend     `mapstructure:"openai"`
	VLLM       VLLMBackend       `mapstructure:"vllm"`
	Anthropic  AnthropicBackend  `mapstructure:"anthropic"`
}

type RouterRule struct {
	Model   string `mapstructure:"model"`
	Backend string `mapstructure:"backend"`
}

type RouterConfig struct {
	DefaultBackend string       `mapstructure:"default_backend"`
	Rules          []RouterRule `mapstructure:"rules"`
	Canaries       []Canary     `mapstructure:"canaries"`
}

type WeightedBackend struct {
	Name   string `mapstructure:"name"`
	Weight int    `mapstructure:"weight"`
}

type Canary struct {
	Model    string            `mapstructure:"model"`
	Backends []WeightedBackend `mapstructure:"backends"`
}

func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")

	// Defaults
	v.SetDefault("server.port", 8080)
	v.SetDefault("auth.api_key", "dev-key")
	v.SetDefault("auth.admin_key", "")
	v.SetDefault("backends.echo.enabled", true)
	v.SetDefault("router.default_backend", "echo")
	v.SetDefault("backends.ollama.enabled", false)
	v.SetDefault("backends.ollama.host", "http://localhost:11434")
	v.SetDefault("backends.openai.enabled", false)
	v.SetDefault("backends.openai.base_url", "https://api.openai.com/v1")
	v.SetDefault("backends.vllm.enabled", false)
	v.SetDefault("backends.vllm.base_url", "http://localhost:8000/v1")
	v.SetDefault("backends.anthropic.enabled", false)
	v.SetDefault("backends.anthropic.base_url", "https://api.anthropic.com/v1")
	v.SetDefault("backends.anthropic.version", "2023-06-01")
	// Redis + Limits
	v.SetDefault("redis.enabled", false)
	v.SetDefault("redis.addr", "localhost:6379")
	v.SetDefault("redis.db", 0)
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.tls", false)
	v.SetDefault("limits.rate_rps", 5)
	v.SetDefault("limits.burst", 10)
	// Resilience
	v.SetDefault("resilience.retries.max_attempts", 2)
	v.SetDefault("resilience.retries.max_elapsed_ms", 1500)
	v.SetDefault("resilience.breaker.enabled", false)
	v.SetDefault("resilience.breaker.failure_threshold", 5)
	v.SetDefault("resilience.breaker.reset_timeout_ms", 30000)

	// Env overrides: PINEX__SERVER__PORT, PINEX__AUTH__API_KEY
	v.SetEnvPrefix("PINEX")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	cfg.Server.Port = v.GetInt("server.port")
	cfg.Auth.APIKey = v.GetString("auth.api_key")
	cfg.Auth.AdminKey = v.GetString("auth.admin_key")
	// Redis
	cfg.Redis = RedisConfig{
		Enabled:  v.GetBool("redis.enabled"),
		Addr:     v.GetString("redis.addr"),
		DB:       v.GetInt("redis.db"),
		Password: v.GetString("redis.password"),
		TLS:      v.GetBool("redis.tls"),
	}
	// Limits
	cfg.Limits = LimitsConfig{
		RateRPS: v.GetInt("limits.rate_rps"),
		Burst:   v.GetInt("limits.burst"),
	}
	// Resilience
	cfg.Resilience = ResilienceConfig{
		Retries: RetryConfig{
			MaxAttempts:  v.GetInt("resilience.retries.max_attempts"),
			MaxElapsedMS: v.GetInt("resilience.retries.max_elapsed_ms"),
		},
		Breaker: BreakerConfig{
			Enabled:          v.GetBool("resilience.breaker.enabled"),
			FailureThreshold: v.GetInt("resilience.breaker.failure_threshold"),
			ResetTimeoutMS:   v.GetInt("resilience.breaker.reset_timeout_ms"),
		},
	}

	if k := os.Getenv("API_KEY"); k != "" {
		cfg.Auth.APIKey = k
	}

	return &cfg, nil
}

// Redis + Limits configs
type RedisConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	Addr     string `mapstructure:"addr"`
	DB       int    `mapstructure:"db"`
	Password string `mapstructure:"password"`
	TLS      bool   `mapstructure:"tls"`
}

type LimitsConfig struct {
	RateRPS int `mapstructure:"rate_rps"`
	Burst   int `mapstructure:"burst"`
}

type ResilienceConfig struct {
	Retries RetryConfig   `mapstructure:"retries"`
	Breaker BreakerConfig `mapstructure:"breaker"`
}

type RetryConfig struct {
	MaxAttempts  int `mapstructure:"max_attempts"`
	MaxElapsedMS int `mapstructure:"max_elapsed_ms"`
}

type BreakerConfig struct {
	Enabled          bool `mapstructure:"enabled"`
	FailureThreshold int  `mapstructure:"failure_threshold"`
	ResetTimeoutMS   int  `mapstructure:"reset_timeout_ms"`
}
