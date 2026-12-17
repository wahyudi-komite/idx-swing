package marketdata

import (
	"context"
	"errors"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
)

// Supported OHLCV adjustment series modes. Raw and adjusted series must remain separate.
const (
	AdjustmentRaw      = "raw"
	AdjustmentSplit    = "split"
	AdjustmentDividend = "dividend"
	AdjustmentAll      = "all"
)

var (
	// ErrProviderNotConfigured indicates missing API credentials for the provider.
	ErrProviderNotConfigured = errors.New("marketdata: provider credentials not configured")
	// ErrProviderContractUnverified indicates the provider adapter cannot execute live
	// calls until its endpoint paths and JSON payload schema are verified against a real
	// authenticated response and covered by sanitized fixture tests.
	ErrProviderContractUnverified = errors.New("marketdata: provider live API contract not yet verified")
	// ErrRateLimited indicates the upstream provider rejected a request due to quota or rate limit.
	ErrRateLimited = errors.New("marketdata: provider rate limit exceeded")
	// ErrUnsupportedAdjustment indicates the provider does not support the requested adjustment mode.
	ErrUnsupportedAdjustment = errors.New("marketdata: unsupported adjustment type")
)

// Instrument is the normalized IDX security master record.
type Instrument struct {
	Symbol          string
	CompanyName     string
	ExchangeCode    string
	AssetClass      string
	ListingStatus   string
	SpecialNotation string
	IsActive        bool
	SourceProvider  string
	SourceID        string
}

// DailyBar is a normalized daily OHLCV bar with exact decimal prices.
// ValueTraded is nil when the provider does not supply an authoritative traded value.
// IsNoTrade marks legitimate zero-volume / no-trade sessions explicitly.
type DailyBar struct {
	Symbol          string
	TradingDate     time.Time
	Open            decimal.Fixed
	High            decimal.Fixed
	Low             decimal.Fixed
	Close           decimal.Fixed
	Volume          uint64
	ValueTraded     *decimal.Fixed
	IsNoTrade       bool
	AdjustmentType  string
	Provider        string
	SourceTimestamp *time.Time
}

// ProviderStatus summarizes adapter configuration and contract-verification state.
type ProviderStatus struct {
	Name             string   `json:"name"`
	BaseURL          string   `json:"base_url"`
	Configured       bool     `json:"configured"`
	ContractVerified bool     `json:"contract_verified"`
	SupportedModes   []string `json:"supported_adjustment_modes"`
	Notes            string   `json:"notes"`
}

// Provider defines the normalized contract for IDX market data adapters.
type Provider interface {
	Name() string
	Status() ProviderStatus
	ContractVerified() bool
	ListIDXInstruments(ctx context.Context) ([]Instrument, error)
	DailyBars(ctx context.Context, symbol string, from, to time.Time, adjustmentType string) ([]DailyBar, error)
}
