package marketdata

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestResilientClientRetries429And5xxOnly(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		switch n {
		case 1:
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
		case 2:
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	}))
	defer srv.Close()

	client := NewResilientClient(HTTPClientOptions{
		Timeout:      2 * time.Second,
		MaxRetries:   3,
		RateLimitRPS: 1000,
		BaseBackoff:  5 * time.Millisecond,
		MaxBackoff:   20 * time.Millisecond,
	})

	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	resp, err := client.Do(context.Background(), req)
	if err != nil {
		t.Fatalf("expected retry to succeed, got %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || string(body) != `{"ok":true}` {
		t.Fatalf("unexpected response status=%d body=%s", resp.StatusCode, string(body))
	}
	if calls.Load() != 3 {
		t.Fatalf("expected 3 attempts, got %d", calls.Load())
	}
}

func TestResilientClientDoesNotRetry401(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	client := NewResilientClient(HTTPClientOptions{
		Timeout:     2 * time.Second,
		MaxRetries:  3,
		BaseBackoff: 5 * time.Millisecond,
	})
	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	resp, err := client.Do(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
	if calls.Load() != 1 {
		t.Fatalf("expected 1 attempt for 401, got %d", calls.Load())
	}
}

func TestResilientClientRedactsSecretsInErrors(t *testing.T) {
	secret := "super-secret-api-key-xyz"
	client := NewResilientClient(HTTPClientOptions{
		Timeout:     100 * time.Millisecond,
		MaxRetries:  0,
		BaseBackoff: 1 * time.Millisecond,
		Secrets:     []string{secret},
	})
	req, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:1/?apikey="+secret, nil)
	_, err := client.Do(context.Background(), req)
	if err == nil {
		t.Fatal("expected network error")
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("secret leaked in error: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "[REDACTED]") {
		t.Fatalf("expected redacted marker in error: %s", err.Error())
	}
}
