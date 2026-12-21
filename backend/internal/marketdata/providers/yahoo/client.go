package yahoo

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
)

const (
	// ProviderName is the canonical identifier for the Yahoo Finance adapter.
	ProviderName = "yahoo"
	// DefaultBaseURL is the Yahoo Finance v8 Chart API base URL.
	DefaultBaseURL = "https://query1.finance.yahoo.com"
	userAgent      = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

//go:embed idx_instruments.json
var embeddedInstrumentsJSON []byte

var wibZone = time.FixedZone("WIB", 7*3600)

type instrumentSeed struct {
	Symbol          string `json:"symbol"`
	CompanyName     string `json:"company_name"`
	Board           string `json:"board"`
	ListingStatus   string `json:"listing_status"`
	SpecialNotation string `json:"special_notation"`
	IsActive        bool   `json:"is_active"`
}

// Client implements marketdata.Provider for free Yahoo Finance v8 Chart API (.JK equities).
type Client struct {
	baseURL         string
	instrumentsFile string
	httpClient      *marketdata.ResilientClient
}

// New constructs a Yahoo Finance adapter. No API key is required.
func New(baseURL, instrumentsFile string, httpClient *marketdata.ResilientClient) *Client {
	u := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if u == "" {
		u = DefaultBaseURL
	}
	if httpClient == nil {
		httpClient = marketdata.NewResilientClient(marketdata.HTTPClientOptions{
			Timeout:      15 * time.Second,
			MaxRetries:   3,
			RateLimitRPS: 4,
		})
	}
	return &Client{
		baseURL:         u,
		instrumentsFile: strings.TrimSpace(instrumentsFile),
		httpClient:      httpClient,
	}
}

func (c *Client) Name() string { return ProviderName }

func (c *Client) ContractVerified() bool { return true }

func (c *Client) Status() marketdata.ProviderStatus {
	return marketdata.ProviderStatus{
		Name:             ProviderName,
		BaseURL:          c.baseURL,
		Configured:       true,
		ContractVerified: true,
		SupportedModes:   []string{marketdata.AdjustmentRaw},
		Notes:            "Free Yahoo Finance v8 Chart API (.JK). No API key required; daily ValueTraded estimated as Close*Volume.",
	}
}

// ListIDXInstruments loads the IDX equity master list from YAHOO_INSTRUMENTS_FILE if configured,
// otherwise from the embedded IDX instrument catalog.
func (c *Client) ListIDXInstruments(ctx context.Context) ([]marketdata.Instrument, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	raw := embeddedInstrumentsJSON
	if c.instrumentsFile != "" {
		data, err := os.ReadFile(c.instrumentsFile)
		if err != nil {
			return nil, fmt.Errorf("yahoo: read instruments file %q: %w", c.instrumentsFile, err)
		}
		raw = data
	}

	var seeds []instrumentSeed
	if err := json.Unmarshal(raw, &seeds); err != nil {
		return nil, fmt.Errorf("yahoo: decode instruments catalog: %w", err)
	}

	out := make([]marketdata.Instrument, 0, len(seeds))
	for _, s := range seeds {
		sym, err := marketdata.NormalizeSymbol(s.Symbol)
		if err != nil {
			continue
		}
		status := strings.ToLower(strings.TrimSpace(s.ListingStatus))
		if status == "" {
			status = "active"
		}
		out = append(out, marketdata.Instrument{
			Symbol:          sym,
			CompanyName:     strings.TrimSpace(s.CompanyName),
			ExchangeCode:    "IDX",
			AssetClass:      "equity",
			ListingStatus:   status,
			SpecialNotation: strings.TrimSpace(s.SpecialNotation),
			IsActive:        s.IsActive,
			SourceProvider:  ProviderName,
			SourceID:        sym + ".JK",
		})
	}
	return out, nil
}

type chartResponse struct {
	Chart struct {
		Result []struct {
			Meta struct {
				Symbol string `json:"symbol"`
			} `json:"meta"`
			Timestamp  []int64 `json:"timestamp"`
			Indicators struct {
				Quote []struct {
					Open   []*float64 `json:"open"`
					High   []*float64 `json:"high"`
					Low    []*float64 `json:"low"`
					Close  []*float64 `json:"close"`
					Volume []*int64   `json:"volume"`
				} `json:"quote"`
			} `json:"indicators"`
		} `json:"result"`
		Error *struct {
			Code        string `json:"code"`
			Description string `json:"description"`
		} `json:"error"`
	} `json:"chart"`
}

// DailyBars fetches daily OHLCV bars from Yahoo Finance v8 Chart API for an IDX ticker.
func (c *Client) DailyBars(ctx context.Context, symbol string, from, to time.Time, adjustmentType string) ([]marketdata.DailyBar, error) {
	if adjustmentType != marketdata.AdjustmentRaw {
		return nil, fmt.Errorf("%w: yahoo supports raw series only, got %q", marketdata.ErrUnsupportedAdjustment, adjustmentType)
	}
	sym, err := marketdata.NormalizeSymbol(symbol)
	if err != nil {
		return nil, err
	}

	fromDay := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, wibZone)
	// Add 1 day to period2 because Yahoo Finance period2 is exclusive.
	toDay := time.Date(to.Year(), to.Month(), to.Day(), 23, 59, 59, 0, wibZone).Add(24 * time.Hour)
	if !toDay.After(fromDay) {
		toDay = fromDay.Add(48 * time.Hour)
	}

	yahooSym := url.PathEscape(sym + ".JK")
	endpoint := fmt.Sprintf(
		"%s/v8/finance/chart/%s?period1=%d&period2=%d&interval=1d&includeAdjustedClose=false",
		c.baseURL, yahooSym, fromDay.Unix(), toDay.Unix(),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("yahoo: build request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("yahoo: read response: %w", err)
	}

	// Unknown/delisted tickers on Yahoo return 404; treat as empty series so batch sync continues.
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("yahoo: HTTP %d for %s", resp.StatusCode, sym)
	}

	var parsed chartResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("yahoo: decode chart JSON for %s: %w", sym, err)
	}
	if parsed.Chart.Error != nil {
		code := strings.ToLower(parsed.Chart.Error.Code)
		if strings.Contains(code, "not found") || code == "not_found" {
			return nil, nil
		}
		return nil, fmt.Errorf("yahoo: API error %s: %s", parsed.Chart.Error.Code, parsed.Chart.Error.Description)
	}
	if len(parsed.Chart.Result) == 0 || len(parsed.Chart.Result[0].Indicators.Quote) == 0 {
		return nil, nil
	}

	res := parsed.Chart.Result[0]
	q := res.Indicators.Quote[0]
	n := len(res.Timestamp)

	fromDateUTC := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	toDateUTC := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.UTC)
	nowCutoff := time.Now().UTC().Add(24 * time.Hour)

	byDate := make(map[string]marketdata.DailyBar, n)
	for i := 0; i < n; i++ {
		if i >= len(q.Open) || i >= len(q.High) || i >= len(q.Low) || i >= len(q.Close) {
			break
		}
		if q.Open[i] == nil || q.High[i] == nil || q.Low[i] == nil || q.Close[i] == nil {
			continue
		}
		oVal, hVal, lVal, cVal := *q.Open[i], *q.High[i], *q.Low[i], *q.Close[i]
		if oVal <= 0 || hVal <= 0 || lVal <= 0 || cVal <= 0 ||
			math.IsNaN(oVal) || math.IsNaN(hVal) || math.IsNaN(lVal) || math.IsNaN(cVal) {
			continue
		}

		ts := time.Unix(res.Timestamp[i], 0).UTC()
		wibTime := ts.In(wibZone)
		tradingDate := time.Date(wibTime.Year(), wibTime.Month(), wibTime.Day(), 0, 0, 0, 0, time.UTC)
		if tradingDate.Before(fromDateUTC) || tradingDate.After(toDateUTC) || tradingDate.After(nowCutoff) {
			continue
		}

		var vol uint64
		if i < len(q.Volume) && q.Volume[i] != nil && *q.Volume[i] > 0 {
			vol = uint64(*q.Volume[i])
		}

		openDec, err1 := decimal.FromFloat(oVal)
		highDec, err2 := decimal.FromFloat(hVal)
		lowDec, err3 := decimal.FromFloat(lVal)
		closeDec, err4 := decimal.FromFloat(cVal)
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			continue
		}

		isNoTrade := vol == 0
		var valueTraded *decimal.Fixed
		if isNoTrade {
			// Normalize flat reference price for zero-volume no-trade sessions.
			openDec, highDec, lowDec = closeDec, closeDec, closeDec
		} else {
			if highDec < openDec {
				highDec = openDec
			}
			if highDec < closeDec {
				highDec = closeDec
			}
			if lowDec > openDec {
				lowDec = openDec
			}
			if lowDec > closeDec {
				lowDec = closeDec
			}
			if highDec < lowDec {
				highDec, lowDec = lowDec, highDec
			}
			// Estimate daily traded value as Close * Volume for liquidity screening.
			if est, err := decimal.FromFloat(math.Round(cVal * float64(vol))); err == nil && est > 0 {
				valueTraded = &est
			}
		}

		srcTS := ts
		bar := marketdata.DailyBar{
			Symbol:          sym,
			TradingDate:     tradingDate,
			Open:            openDec,
			High:            highDec,
			Low:             lowDec,
			Close:           closeDec,
			Volume:          vol,
			ValueTraded:     valueTraded,
			IsNoTrade:       isNoTrade,
			AdjustmentType:  marketdata.AdjustmentRaw,
			Provider:        ProviderName,
			SourceTimestamp: &srcTS,
		}
		if err := marketdata.ValidateBar(bar); err != nil {
			continue
		}
		byDate[tradingDate.Format("2006-01-02")] = bar
	}

	bars := make([]marketdata.DailyBar, 0, len(byDate))
	for _, b := range byDate {
		bars = append(bars, b)
	}
	sort.Slice(bars, func(i, j int) bool {
		return bars[i].TradingDate.Before(bars[j].TradingDate)
	})
	return bars, nil
}
