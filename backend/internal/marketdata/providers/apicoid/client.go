package apicoid

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
)

const ProviderName = "apicoid"

// Client is the fallback IDX market data adapter for API.co.id (use.api.co.id, header x-api-co-id).
// Per PRD Section 6.1 and Section 14 Rule 4, live requests remain disabled until
// exact IDX instrument and daily OHLCV response schemas, pagination, quotas, and
// adjustment mode compatibility are verified against authenticated live responses.
type Client struct {
	baseURL string
	apiKey  string
	http    *marketdata.ResilientClient
}

// New creates an API.co.id fallback provider client.
func New(baseURL, apiKey string, httpClient *marketdata.ResilientClient) *Client {
	return &Client{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		apiKey:  strings.TrimSpace(apiKey),
		http:    httpClient,
	}
}

func (c *Client) Name() string {
	return ProviderName
}

func (c *Client) ContractVerified() bool {
	return false
}

func (c *Client) Status() marketdata.ProviderStatus {
	notes := "Fallback provider. Awaiting APICOID_API_KEY and verified live /idx/v2 response schema."
	if c.apiKey != "" {
		notes = "API key configured, but live /idx/v2 instrument and OHLCV response fixtures must be verified before enabling fallback."
	}
	return marketdata.ProviderStatus{
		Name:             ProviderName,
		BaseURL:          c.baseURL,
		Configured:       c.apiKey != "",
		ContractVerified: false,
		SupportedModes:   []string{},
		Notes:            notes,
	}
}

func (c *Client) ListIDXInstruments(_ context.Context) ([]marketdata.Instrument, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("%s: %w", ProviderName, marketdata.ErrProviderNotConfigured)
	}
	return nil, fmt.Errorf("%s: %w (capture authenticated /idx/v2 instrument response and add fixture test first)", ProviderName, marketdata.ErrProviderContractUnverified)
}

func (c *Client) DailyBars(_ context.Context, _ string, _, _ time.Time, _ string) ([]marketdata.DailyBar, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("%s: %w", ProviderName, marketdata.ErrProviderNotConfigured)
	}
	return nil, fmt.Errorf("%s: %w (capture authenticated /idx/v2 daily OHLCV response and add fixture test first)", ProviderName, marketdata.ErrProviderContractUnverified)
}
