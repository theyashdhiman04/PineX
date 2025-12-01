package backends

import (
    "context"
)

// CompletionRequest is the request contract for backend clients.
type CompletionRequest struct {
    Model  string
    Prompt string
}

// CompletionResponse is the response contract for backend clients.
type CompletionResponse struct {
    Model  string
    Output string
}

// Client defines the minimal LLM backend interface PineX uses.
type Client interface {
    Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error)
    // Stream streams incremental completion chunks; the channel closes when done or ctx is canceled.
    Stream(ctx context.Context, req CompletionRequest) (<-chan []byte, error)
}

