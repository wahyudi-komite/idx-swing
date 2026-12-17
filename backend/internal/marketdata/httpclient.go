package marketdata

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ResilientClient wraps net/http with rate limiting, bounded retries for transient
// errors (429/5xx/network), Retry-After honoring, and secret redaction.
type ResilientClient struct {
	httpClient  *http.Client
	maxRetries  int
	baseBackoff time.Duration
	maxBackoff  time.Duration
	minInterval time.Duration
	secrets     []string

	mu          sync.Mutex
	nextAllowed time.Time
}

// HTTPClientOptions configures ResilientClient.
type HTTPClientOptions struct {
	Timeout      time.Duration
	MaxRetries   int
	RateLimitRPS float64
	BaseBackoff  time.Duration
	MaxBackoff   time.Duration
	Secrets      []string
	Transport    http.RoundTripper
}

// NewResilientClient constructs a bounded, rate-limited HTTP client for market-data providers.
func NewResilientClient(opts HTTPClientOptions) *ResilientClient {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	baseBackoff := opts.BaseBackoff
	if baseBackoff <= 0 {
		baseBackoff = 500 * time.Millisecond
	}
	maxBackoff := opts.MaxBackoff
	if maxBackoff <= 0 {
		maxBackoff = 15 * time.Second
	}
	var minInterval time.Duration
	if opts.RateLimitRPS > 0 {
		minInterval = time.Duration(float64(time.Second) / opts.RateLimitRPS)
	}
	return &ResilientClient{
		httpClient: &http.Client{
			Timeout:   timeout,
			Transport: opts.Transport,
		},
		maxRetries:  opts.MaxRetries,
		baseBackoff: baseBackoff,
		maxBackoff:  maxBackoff,
		minInterval: minInterval,
		secrets:     opts.Secrets,
	}
}

// Do executes req with rate limiting and transient-only retries.
// Callers must pass requests whose body is nil or replayable via GetBody.
func (c *ResilientClient) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	var lastErr error
	attempts := c.maxRetries + 1
	if attempts < 1 {
		attempts = 1
	}

	for attempt := 0; attempt < attempts; attempt++ {
		if err := c.waitRateLimit(ctx); err != nil {
			return nil, c.sanitizeError(err)
		}

		cloned := req.Clone(ctx)
		if req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, c.sanitizeError(err)
			}
			cloned.Body = body
		}

		resp, err := c.httpClient.Do(cloned)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, c.sanitizeError(ctx.Err())
			}
			if attempt < attempts-1 {
				if waitErr := sleepWithContext(ctx, c.backoffDuration(attempt)); waitErr != nil {
					return nil, c.sanitizeError(waitErr)
				}
				continue
			}
			return nil, c.sanitizeError(fmt.Errorf("http request failed after %d attempts: %w", attempts, lastErr))
		}

		// Non-transient status codes return immediately (including 2xx and 4xx except 429).
		if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode < 500 {
			return resp, nil
		}

		retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()

		if resp.StatusCode == http.StatusTooManyRequests {
			lastErr = fmt.Errorf("%w: HTTP 429", ErrRateLimited)
		} else {
			lastErr = fmt.Errorf("transient upstream HTTP %d", resp.StatusCode)
		}

		if attempt < attempts-1 {
			wait := c.backoffDuration(attempt)
			if retryAfter > wait {
				wait = retryAfter
			}
			if wait > c.maxBackoff {
				wait = c.maxBackoff
			}
			if waitErr := sleepWithContext(ctx, wait); waitErr != nil {
				return nil, c.sanitizeError(waitErr)
			}
			continue
		}
	}

	return nil, c.sanitizeError(fmt.Errorf("upstream failed after %d attempts: %w", attempts, lastErr))
}

func (c *ResilientClient) waitRateLimit(ctx context.Context) error {
	if c.minInterval <= 0 {
		return nil
	}
	c.mu.Lock()
	now := time.Now()
	wait := time.Duration(0)
	if now.Before(c.nextAllowed) {
		wait = c.nextAllowed.Sub(now)
		c.nextAllowed = c.nextAllowed.Add(c.minInterval)
	} else {
		c.nextAllowed = now.Add(c.minInterval)
	}
	c.mu.Unlock()

	if wait > 0 {
		return sleepWithContext(ctx, wait)
	}
	return nil
}

func (c *ResilientClient) backoffDuration(attempt int) time.Duration {
	d := c.baseBackoff << attempt
	if d > c.maxBackoff || d <= 0 {
		return c.maxBackoff
	}
	return d
}

func (c *ResilientClient) sanitizeError(err error) error {
	if err == nil || len(c.secrets) == 0 {
		return err
	}
	msg := err.Error()
	changed := false
	for _, s := range c.secrets {
		if s != "" && strings.Contains(msg, s) {
			msg = strings.ReplaceAll(msg, s, "[REDACTED]")
			changed = true
		}
	}
	if !changed {
		return err
	}
	return fmt.Errorf("%s", msg)
}

func parseRetryAfter(header string) time.Duration {
	h := strings.TrimSpace(header)
	if h == "" {
		return 0
	}
	if secs, err := strconv.Atoi(h); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if ts, err := http.ParseTime(h); err == nil {
		if delta := time.Until(ts); delta > 0 {
			return delta
		}
	}
	return 0
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
