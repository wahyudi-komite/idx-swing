package marketdata

import (
	"context"
	"time"
)

type Instrument struct {
	Symbol        string
	CompanyName   string
	ExchangeCode  string
	AssetClass    string
	ListingStatus string
	SourceID      string
}

type DailyBar struct {
	Symbol         string
	TradingDate    time.Time
	Open           float64
	High           float64
	Low            float64
	Close          float64
	Volume         uint64
	AdjustmentType string
	Provider       string
}

type Provider interface {
	Name() string
	ListIDXInstruments(ctx context.Context) ([]Instrument, error)
	DailyBars(ctx context.Context, symbol string, from, to time.Time) ([]DailyBar, error)
}
