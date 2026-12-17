package providers_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata/providers/apicoid"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata/providers/datacedar"
)

func TestGuardedProvidersRefuseUnverifiedLiveCalls(t *testing.T) {
	ctx := context.Background()
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

	dcUnconfigured := datacedar.New("https://api.datacedar.com/v3", "", nil)
	if _, err := dcUnconfigured.ListIDXInstruments(ctx); !errors.Is(err, marketdata.ErrProviderNotConfigured) {
		t.Fatalf("expected ErrProviderNotConfigured, got %v", err)
	}

	dcConfigured := datacedar.New("https://api.datacedar.com/v3", "dummy-key", nil)
	if dcConfigured.ContractVerified() {
		t.Fatal("datacedar should not claim ContractVerified before live fixtures exist")
	}
	if _, err := dcConfigured.DailyBars(ctx, "BUMI", from, to, marketdata.AdjustmentRaw); !errors.Is(err, marketdata.ErrProviderContractUnverified) {
		t.Fatalf("expected ErrProviderContractUnverified, got %v", err)
	}

	apiUnconfigured := apicoid.New("https://use.api.co.id", "", nil)
	if _, err := apiUnconfigured.ListIDXInstruments(ctx); !errors.Is(err, marketdata.ErrProviderNotConfigured) {
		t.Fatalf("expected ErrProviderNotConfigured, got %v", err)
	}

	apiConfigured := apicoid.New("https://use.api.co.id", "dummy-key", nil)
	if apiConfigured.ContractVerified() {
		t.Fatal("apicoid should not claim ContractVerified before live fixtures exist")
	}
	if _, err := apiConfigured.DailyBars(ctx, "BUMI", from, to, marketdata.AdjustmentRaw); !errors.Is(err, marketdata.ErrProviderContractUnverified) {
		t.Fatalf("expected ErrProviderContractUnverified, got %v", err)
	}
}
