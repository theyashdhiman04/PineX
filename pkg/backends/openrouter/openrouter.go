package openrouter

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

var (
	ErrNotConfigured = errors.New("openrouter: not configured")
)

type Config struct {
	APIKey  string
	BaseURL string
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
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://openrouter.ai/api/v1"
	}
	return &Client{
		cfg:    cfg,
		client: &http.Client{Timeout: cfg.Timeout},
	}
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type chatReq struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Stream   bool          `json:"stream,omitempty"`
}
type chatChoice struct {
	Message chatMessage `json:"message"`
}
type chatResp struct {
	Choices []chatChoice `json:"choices"`
}

func stripPrefix(model, prefix string) string {
	if strings.HasPrefix(model, prefix+":") {
		return model[len(prefix)+1:]
	}
	return model
}

func (c *Client) Complete(ctx context.Context, req backends.CompletionRequest) (backends.CompletionResponse, error) {
	if c.cfg.APIKey == "" || c.cfg.BaseURL == "" {
		return backends.CompletionResponse{}, ErrNotConfigured
	}
	model := stripPrefix(req.Model, "openrouter")
	body, _ := json.Marshal(chatReq{
		Model:    model,
		Messages: []chatMessage{{Role: "user", Content: req.Prompt}},
	})
	url := strings.TrimRight(c.cfg.BaseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return backends.CompletionResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return backends.CompletionResponse{}, err
	}
    defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return backends.CompletionResponse{}, fmt.Errorf("openrouter: http %d: %s", resp.StatusCode, string(b))
	}
	var cr chatResp
	if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
		return backends.CompletionResponse{}, err
	}
	var out string
	if len(cr.Choices) > 0 {
		out = cr.Choices[0].Message.Content
	}
	return backends.CompletionResponse{Model: model, Output: out}, nil
}

func (c *Client) Stream(ctx context.Context, req backends.CompletionRequest) (<-chan []byte, error) {
	if c.cfg.APIKey == "" || c.cfg.BaseURL == "" {
		return nil, ErrNotConfigured
	}
	model := stripPrefix(req.Model, "openrouter")
	body, _ := json.Marshal(struct {
		Model    string        `json:"model"`
		Messages []chatMessage `json:"messages"`
		Stream   bool          `json:"stream"`
	}{Model: model, Messages: []chatMessage{{Role: "user", Content: req.Prompt}}, Stream: true})
	url := strings.TrimRight(c.cfg.BaseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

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
			line, err := reader.ReadString('\n')
			if err != nil {
				if errors.Is(err, io.EOF) {
					return
				}
				return
			}
			line = strings.TrimSpace(line)
			if line == "" || !strings.HasPrefix(line, "data:") {
				continue
			}
			payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if payload == "[DONE]" {
				return
			}
			var obj map[string]any
			if err := json.Unmarshal([]byte(payload), &obj); err == nil {
				if choices, ok := obj["choices"].([]any); ok && len(choices) > 0 {
					if choice, ok := choices[0].(map[string]any); ok {
						if delta, ok := choice["delta"].(map[string]any); ok {
							if cstr, ok := delta["content"].(string); ok && cstr != "" {
								ch <- []byte(cstr)
								continue
							}
						}
						if msg, ok := choice["message"].(map[string]any); ok {
							if cstr, ok := msg["content"].(string); ok && cstr != "" {
								ch <- []byte(cstr)
								continue
							}
						}
					}
				}
			}
		}
	}()
	return ch, nil
}
