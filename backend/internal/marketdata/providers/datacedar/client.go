package datacedar

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
)

const ProviderName = "datacedar"

// Client is the primary IDX market data adapter for DataCedar.
// Per PRD Section 14 Rule 4, live requests remain disabled until official endpoint
// paths, pagination parameters, and JSON payload schemas are verified against an
// authenticated response and covered by sanitized fixture tests.
type Client struct {
	baseURL string
	apiKey  string
	http    *marketdata.ResilientClient
}

// New creates a DataCedar provider client.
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
	notes := "Awaiting DATACEDAR_API_KEY and verified authenticated live IDX response schema."
	if c.apiKey != "" {
		notes = "API key configured, but live IDX endpoint paths and JSON response fixtures must be verified before enabling sync."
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
	return nil, fmt.Errorf("%s: %w (capture authenticated IDX instrument response and add fixture test first)", ProviderName, marketdata.ErrProviderContractUnverified)
}

func (c *Client) DailyBars(_ context.Context, _ string, _, _ time.Time, _ string) ([]marketdata.DailyBar, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("%s: %w", ProviderName, marketdata.ErrProviderNotConfigured)
	}
	return nil, fmt.Errorf("%s: %w (capture authenticated IDX daily OHLCV response and add fixture test first)", ProviderName, marketdata.ErrProviderContractUnverified)
}
