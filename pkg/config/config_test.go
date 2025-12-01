package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "cfg.yaml")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return p
}

func TestLoad_ConfigAndEnvPrecedence(t *testing.T) {
	yaml := "" +
		"server:\n" +
		"  port: 8081\n" +
		"auth:\n" +
		"  api_key: file-key\n"
	p := writeTempConfig(t, yaml)

	t.Setenv("PINEX__SERVER__PORT", "")
	t.Setenv("API_KEY", "")
	cfg, err := Load(p)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Server.Port != 8081 {
		t.Fatalf("expected port 8081, got %d", cfg.Server.Port)
	}
	if cfg.Auth.APIKey != "file-key" {
		t.Fatalf("expected api_key 'file-key', got %q", cfg.Auth.APIKey)
	}

	t.Setenv("PINEX_SERVER_PORT", "9090")
	cfg, err = Load(p)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Server.Port != 9090 {
		t.Fatalf("expected port 9090 from env, got %d", cfg.Server.Port)
	}

	t.Setenv("API_KEY", "env-key")
	cfg, err = Load(p)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Auth.APIKey != "env-key" {
		t.Fatalf("expected api_key 'env-key', got %q", cfg.Auth.APIKey)
	}
}
