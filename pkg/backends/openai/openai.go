package openai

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
		cfg.BaseURL = "https://api.openai.com/v1"
	}
	return &Client{cfg: cfg, client: &http.Client{Timeout: cfg.Timeout}}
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
	Message *chatMessage `json:"message,omitempty"`
	Delta   *chatMessage `json:"delta,omitempty"`
}
type chatResp struct {
	Choices []chatChoice `json:"choices"`
}

func (c *Client) Complete(ctx context.Context, req backends.CompletionRequest) (backends.CompletionResponse, error) {
	if c.cfg.APIKey == "" {
		return backends.CompletionResponse{}, fmt.Errorf("openai: missing api key")
	}
	body, _ := json.Marshal(chatReq{
		Model:    req.Model,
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
		return backends.CompletionResponse{}, fmt.Errorf("openai: http %d: %s", resp.StatusCode, string(b))
	}
	var cr chatResp
	if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
		return backends.CompletionResponse{}, err
	}
	var out string
	if len(cr.Choices) > 0 {
		if cr.Choices[0].Message != nil {
			out = cr.Choices[0].Message.Content
		}
	}
	return backends.CompletionResponse{Model: req.Model, Output: out}, nil
}

func (c *Client) Stream(ctx context.Context, req backends.CompletionRequest) (<-chan []byte, error) {
	if c.cfg.APIKey == "" {
		return nil, fmt.Errorf("openai: missing api key")
	}
	body, _ := json.Marshal(chatReq{
		Model:    req.Model,
		Messages: []chatMessage{{Role: "user", Content: req.Prompt}},
		Stream:   true,
	})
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
			var obj chatResp
			if err := json.Unmarshal([]byte(payload), &obj); err == nil {
				if len(obj.Choices) > 0 && obj.Choices[0].Delta != nil {
					if s := obj.Choices[0].Delta.Content; s != "" {
						ch <- []byte(s)
					}
				}
			}
		}
	}()
	return ch, nil
}
