package echo

import (
	"context"
	"testing"
	"time"
)

func TestEchoComplete(t *testing.T) {
	c := New()
	resp, err := c.Complete(context.Background(), struct {
		Model  string
		Prompt string
	}{Model: "echo", Prompt: "hello"})
	if err != nil {
		t.Fatalf("Complete error: %v", err)
	}
	if resp.Output != "echo: hello" {
		t.Fatalf("unexpected output: %q", resp.Output)
	}
}

func TestEchoStream(t *testing.T) {
	c := New()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ch, err := c.Stream(ctx, struct{ Model, Prompt string }{Model: "echo", Prompt: "hi"})
	if err != nil {
		t.Fatalf("Stream error: %v", err)
	}
	count := 0
	for b := range ch {
		if len(b) == 0 {
			t.Fatalf("empty chunk")
		}
		count++
	}
	if count != 5 {
		t.Fatalf("expected 5 chunks, got %d", count)
	}
}
