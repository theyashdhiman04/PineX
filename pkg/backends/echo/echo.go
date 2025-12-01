package echo

import (
	"context"
	"strconv"
	"time"

	"github.com/theyashdhiman04/PineX/pkg/backends"
)

type Client struct{}

func New() *Client { return &Client{} }

func (c *Client) Complete(ctx context.Context, req backends.CompletionRequest) (backends.CompletionResponse, error) {
	return backends.CompletionResponse{
		Model:  valueOr(req.Model, "echo"),
		Output: "echo: " + req.Prompt,
	}, nil
}

func (c *Client) Stream(ctx context.Context, req backends.CompletionRequest) (<-chan []byte, error) {
	ch := make(chan []byte)
	go func() {
		defer close(ch)
		for i := 0; i < 5; i++ {
			select {
			case <-ctx.Done():
				return
			case ch <- []byte("chunk-" + itoa(i)):
			}
			time.Sleep(250 * time.Millisecond)
		}
	}()
	return ch, nil
}

func valueOr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func itoa(i int) string { return fmtInt(i) }

func fmtInt(i int) string {
	if i >= 0 && i < 10 {
		return string('0' + byte(i))
	}
	return strconv.Itoa(i)
}
