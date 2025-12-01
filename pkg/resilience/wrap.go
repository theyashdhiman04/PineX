package resilience

import (
	"context"
	"errors"
	"strings"
	"time"

	backoff "github.com/cenkalti/backoff/v5"
	"github.com/sony/gobreaker"

	"github.com/theyashdhiman04/PineX/pkg/backends"
)

type Client struct {
	inner       backends.Client
	maxAttempts int
	maxElapsed  time.Duration
	cb          *gobreaker.CircuitBreaker
}

type Options struct {
	MaxAttempts      int
	MaxElapsed       time.Duration
	BreakerEnabled   bool
	FailureThreshold uint32
	ResetTimeout     time.Duration
}

func Wrap(inner backends.Client, opts Options) backends.Client {
	var cb *gobreaker.CircuitBreaker
	if opts.BreakerEnabled {
		st := gobreaker.Settings{
			Name:        "backend-cb",
			MaxRequests: 1,
			Interval:    0,
			Timeout:     opts.ResetTimeout,
			ReadyToTrip: func(counts gobreaker.Counts) bool {
				return counts.ConsecutiveFailures >= opts.FailureThreshold
			},
		}
		cb = gobreaker.NewCircuitBreaker(st)
	}
	if opts.MaxAttempts <= 0 {
		opts.MaxAttempts = 1
	}
	return &Client{inner: inner, maxAttempts: opts.MaxAttempts, maxElapsed: opts.MaxElapsed, cb: cb}
}

func (c *Client) Complete(ctx context.Context, req backends.CompletionRequest) (backends.CompletionResponse, error) {
	op := func() (backends.CompletionResponse, error) {
		if c.cb != nil {
			v, err := c.cb.Execute(func() (interface{}, error) {
				return c.inner.Complete(ctx, req)
			})
			if err != nil {
				return backends.CompletionResponse{}, err
			}
			return v.(backends.CompletionResponse), nil
		}
		return c.inner.Complete(ctx, req)
	}

	var lastErr error
	attempt := 0
	b := backoff.NewExponentialBackOff()
	for {
		attempt++
		resp, err := op()
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if !c.shouldRetry(err, attempt) {
			return backends.CompletionResponse{}, err
		}
		if attempt >= c.maxAttempts {
			return backends.CompletionResponse{}, lastErr
		}
		d := b.NextBackOff()
		if d == backoff.Stop {
			return backends.CompletionResponse{}, lastErr
		}
		select {
		case <-ctx.Done():
			return backends.CompletionResponse{}, ctx.Err()
		case <-time.After(d):
		}
	}
}

func (c *Client) Stream(ctx context.Context, req backends.CompletionRequest) (<-chan []byte, error) {
	// For streaming, do a single attempt through the breaker if configured.
	if c.cb != nil {
		v, err := c.cb.Execute(func() (interface{}, error) {
			return c.inner.Stream(ctx, req)
		})
		if err != nil {
			return nil, err
		}
		return v.(<-chan []byte), nil
	}
	return c.inner.Stream(ctx, req)
}

func (c *Client) shouldRetry(err error, attempt int) bool {
	if err == nil {
		return false
	}
	// Do not retry on context cancellation
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	// Heuristic: avoid retry on explicit 4xx messages
	msg := err.Error()
	if strings.Contains(msg, "http ") {
		// crude parse: http <code>:
		for _, code := range []string{"400", "401", "403", "404", "409", "422"} {
			if strings.Contains(msg, "http "+code) {
				return false
			}
		}
	}
	return true
}
