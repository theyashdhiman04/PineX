package anthropic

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
	APIKey  string
	BaseURL string
	Version string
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
		cfg.BaseURL = "https://api.anthropic.com/v1"
	}
	if cfg.Version == "" {
		cfg.Version = "2023-06-01"
	}
	return &Client{cfg: cfg, client: &http.Client{Timeout: cfg.Timeout}}
}

type message struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}
type msgReq struct {
	Model     string    `json:"model"`
	Messages  []message `json:"messages"`
	MaxTokens int       `json:"max_tokens"`
	Stream    bool      `json:"stream,omitempty"`
}
type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}
type msgResp struct {
	Content []contentBlock `json:"content"`
	Model   string         `json:"model"`
}

func (c *Client) Complete(ctx context.Context, req backends.CompletionRequest) (backends.CompletionResponse, error) {
	if c.cfg.APIKey == "" {
		return backends.CompletionResponse{}, fmt.Errorf("anthropic: missing api key")
	}
	body, _ := json.Marshal(msgReq{
		Model:     stripPrefix(req.Model, "anthropic"),
		Messages:  []message{{Role: "user", Content: req.Prompt}},
		MaxTokens: 256,
	})
	url := strings.TrimRight(c.cfg.BaseURL, "/") + "/messages"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return backends.CompletionResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.cfg.APIKey)
	httpReq.Header.Set("anthropic-version", c.cfg.Version)

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return backends.CompletionResponse{}, err
	}
    defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return backends.CompletionResponse{}, fmt.Errorf("anthropic: http %d: %s", resp.StatusCode, string(b))
	}
	var mr msgResp
	if err := json.NewDecoder(resp.Body).Decode(&mr); err != nil {
		return backends.CompletionResponse{}, err
	}
	var out string
	for _, cb := range mr.Content {
		if cb.Type == "text" {
			out += cb.Text
		}
	}
	return backends.CompletionResponse{Model: mr.Model, Output: out}, nil
}

func (c *Client) Stream(ctx context.Context, req backends.CompletionRequest) (<-chan []byte, error) {
	if c.cfg.APIKey == "" {
		return nil, fmt.Errorf("anthropic: missing api key")
	}
	body, _ := json.Marshal(msgReq{
		Model:     stripPrefix(req.Model, "anthropic"),
		Messages:  []message{{Role: "user", Content: req.Prompt}},
		MaxTokens: 256,
		Stream:    true,
	})
	url := strings.TrimRight(c.cfg.BaseURL, "/") + "/messages"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.cfg.APIKey)
	httpReq.Header.Set("anthropic-version", c.cfg.Version)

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
				if t, ok := obj["type"].(string); ok && t == "content_block_delta" {
					if delta, ok := obj["delta"].(map[string]any); ok {
						if dt, ok := delta["type"].(string); ok && dt == "text_delta" {
							if s, ok := delta["text"].(string); ok && s != "" {
								ch <- []byte(s)
							}
						}
					}
				}
				if t, ok := obj["type"].(string); ok && t == "content_block" {
					if cb, ok := obj["content_block"].(map[string]any); ok {
						if typ, _ := cb["type"].(string); typ == "text" {
							if s, ok := cb["text"].(string); ok && s != "" {
								ch <- []byte(s)
							}
						}
					}
				}
			}
		}
	}()
	return ch, nil
}

func stripPrefix(model, prefix string) string {
	if strings.HasPrefix(model, prefix+":") {
		return model[len(prefix)+1:]
	}
	return model
}
