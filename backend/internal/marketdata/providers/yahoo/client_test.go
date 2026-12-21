package yahoo_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata/providers/yahoo"
)

const sampleChartJSON = `{
  "chart": {
    "result": [
      {
        "meta": {
          "currency": "IDR",
          "symbol": "BUMI.JK",
          "exchangeName": "JKT"
        },
        "timestamp": [1765764000, 1765850400, 1765936800],
        "indicators": {
          "quote": [
            {
              "open": [120.0, 124.0, null],
              "high": [126.0, 124.0, null],
              "low": [119.0, 124.0, null],
              "close": [124.0, 124.0, null],
              "volume": [15000000, 0, null]
            }
          ]
        }
      }
    ],
    "error": null
  }
}`

func TestYahooListIDXInstruments(t *testing.T) {
	c := yahoo.New("", "", nil)
	if !c.ContractVerified() {
		t.Fatal("expected yahoo provider to be contract verified")
	}
	list, err := c.ListIDXInstruments(context.Background())
	if err != nil {
		t.Fatalf("ListIDXInstruments error: %v", err)
	}
	if len(list) < 500 {
		t.Fatalf("expected >= 500 embedded IDX instruments, got %d", len(list))
	}
}

func TestYahooDailyBarsParsesFixture(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v8/finance/chart/BUMI.JK" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleChartJSON))
	}))
	defer srv.Close()

	httpClient := marketdata.NewResilientClient(marketdata.HTTPClientOptions{
		Timeout:      5 * time.Second,
		MaxRetries:   0,
		RateLimitRPS: 100,
	})
	c := yahoo.New(srv.URL, "", httpClient)

	from := time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 12, 20, 0, 0, 0, 0, time.UTC)
	bars, err := c.DailyBars(context.Background(), "BUMI", from, to, marketdata.AdjustmentRaw)
	if err != nil {
		t.Fatalf("DailyBars error: %v", err)
	}
	if len(bars) != 2 {
		t.Fatalf("expected 2 valid bars (skipping null bar), got %d", len(bars))
	}
	if bars[0].Close != decimal.FromInt(124) || bars[0].Volume != 15_000_000 || bars[0].IsNoTrade {
		t.Fatalf("unexpected first bar: %+v", bars[0])
	}
	if bars[0].ValueTraded == nil || *bars[0].ValueTraded != decimal.FromInt(1_860_000_000) {
		t.Fatalf("expected estimated ValueTraded=1.86B, got %v", bars[0].ValueTraded)
	}
	if !bars[1].IsNoTrade || bars[1].Volume != 0 || bars[1].ValueTraded != nil {
		t.Fatalf("expected second bar to be no-trade with nil ValueTraded, got %+v", bars[1])
	}
}

func TestYahooDailyBarsHandles404AsEmpty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"chart":{"result":null,"error":{"code":"Not Found","description":"No data found"}}}`))
	}))
	defer srv.Close()

	c := yahoo.New(srv.URL, "", nil)
	bars, err := c.DailyBars(context.Background(), "XXXX", time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC), time.Date(2025, 12, 15, 0, 0, 0, 0, time.UTC), marketdata.AdjustmentRaw)
	if err != nil {
		t.Fatalf("expected nil error on 404, got %v", err)
	}
	if len(bars) != 0 {
		t.Fatalf("expected 0 bars on 404, got %d", len(bars))
	}
}
