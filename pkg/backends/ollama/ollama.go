package ollama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/theyashdhiman04/PineX/pkg/backends"
)

type Config struct {
	Host    string
	Timeout time.Duration
}

type Client struct {
	cfg    Config
	client *http.Client
}

func New(cfg Config) *Client {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 15 * time.Second
	}
	if cfg.Host == "" {
		cfg.Host = "http://localhost:11434"
	}
	return &Client{
		cfg:    cfg,
		client: &http.Client{Timeout: cfg.Timeout},
	}
}

func stripPrefix(model, prefix string) string {
	if strings.HasPrefix(model, prefix+":") {
		return model[len(prefix)+1:]
	}
	return model
}

func (c *Client) Complete(ctx context.Context, req backends.CompletionRequest) (backends.CompletionResponse, error) {
	model := stripPrefix(req.Model, "ollama")
	payload := map[string]any{
		"model":  model,
		"prompt": req.Prompt,
		"stream": false,
	}
	body, _ := json.Marshal(payload)
	url := strings.TrimRight(c.cfg.Host, "/") + "/api/generate"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return backends.CompletionResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return backends.CompletionResponse{}, err
	}
    defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return backends.CompletionResponse{}, fmt.Errorf("ollama: http %d: %s", resp.StatusCode, string(b))
	}
	var out struct {
		Response string `json:"response"`
		Model    string `json:"model"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return backends.CompletionResponse{}, err
	}
	return backends.CompletionResponse{Model: model, Output: out.Response}, nil
}

func (c *Client) Stream(ctx context.Context, req backends.CompletionRequest) (<-chan []byte, error) {
	model := stripPrefix(req.Model, "ollama")
	payload := map[string]any{
		"model":  model,
		"prompt": req.Prompt,
		"stream": true,
	}
	body, _ := json.Marshal(payload)
	url := strings.TrimRight(c.cfg.Host, "/") + "/api/generate"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, err
	}

	ch := make(chan []byte)
	go func() {
        defer close(ch)
        defer func() { _ = resp.Body.Close() }()
		reader := bufio.NewReader(resp.Body)
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}
			line, err := reader.ReadBytes('\n')
			if err != nil {
				if errors.Is(err, io.EOF) {
					return
				}
				return
			}
			line = bytes.TrimSpace(line)
			if len(line) == 0 {
				continue
			}
			var obj map[string]any
			if err := json.Unmarshal(line, &obj); err == nil {
				if s, ok := obj["response"].(string); ok && s != "" {
					ch <- []byte(s)
				}
				if done, ok := obj["done"].(bool); ok && done {
					return
				}
			}
		}
	}()
	return ch, nil
}
