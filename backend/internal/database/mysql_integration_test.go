package database_test

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/wahyudi-komite/idx-swing/backend/internal/database"
	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
	"github.com/wahyudi-komite/idx-swing/backend/internal/ohlcv"
	"github.com/wahyudi-komite/idx-swing/backend/migrations"
)

// TestMySQLMigrationsAndIdempotency runs against a real MySQL 8 instance when
// MYSQL_TEST_DSN is provided (e.g. in GitHub Actions CI or local test DB).
func TestMySQLMigrationsAndIdempotency(t *testing.T) {
	dsn := os.Getenv("MYSQL_TEST_DSN")
	if dsn == "" {
		t.Skip("MYSQL_TEST_DSN not set; skipping live MySQL 8 integration test")
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("MySQL ping failed: %v", err)
	}

	// 1. Migrations apply cleanly and are idempotent on rerun
	if _, err := database.Migrate(ctx, db, migrations.FS); err != nil {
		t.Fatalf("first Migrate failed: %v", err)
	}
	applied2, err := database.Migrate(ctx, db, migrations.FS)
	if err != nil {
		t.Fatalf("second Migrate failed: %v", err)
	}
	if len(applied2) != 0 {
		t.Fatalf("expected 0 migrations on idempotent rerun, got %v", applied2)
	}

	// 2. Instrument upsert idempotency
	instRepo := instruments.NewMySQLRepository(db)
	now := time.Now().UTC()
	items := []marketdata.Instrument{
		{Symbol: "BUMI", CompanyName: "Bumi Resources Tbk", ExchangeCode: "IDX", AssetClass: "equity", IsActive: true, SourceProvider: "fixture"},
	}
	if _, err := instRepo.UpsertBatch(ctx, items, now); err != nil {
		t.Fatalf("first instrument upsert: %v", err)
	}
	if _, err := instRepo.UpsertBatch(ctx, items, now.Add(time.Second)); err != nil {
		t.Fatalf("second instrument upsert: %v", err)
	}
	idMap, err := instRepo.GetIDMap(ctx, []string{"BUMI"})
	if err != nil || idMap["BUMI"] == 0 {
		t.Fatalf("expected BUMI id, got %v err=%v", idMap, err)
	}

	// 3. OHLCV upsert idempotency & raw vs adjusted separation
	ohlcvRepo := ohlcv.NewMySQLRepository(db)
	day := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	val := decimal.FromInt(2_500_000_000)
	bars := []marketdata.DailyBar{
		{Symbol: "BUMI", TradingDate: day, Open: decimal.FromInt(120), High: decimal.FromInt(126), Low: decimal.FromInt(119), Close: decimal.FromInt(124), Volume: 20_000_000, ValueTraded: &val, AdjustmentType: marketdata.AdjustmentRaw, Provider: "fixture"},
		{Symbol: "BUMI", TradingDate: day, Open: decimal.FromInt(120), High: decimal.FromInt(126), Low: decimal.FromInt(119), Close: decimal.FromInt(124), Volume: 20_000_000, ValueTraded: &val, AdjustmentType: marketdata.AdjustmentSplit, Provider: "fixture"},
	}
	if _, err := ohlcvRepo.UpsertBatch(ctx, idMap, bars); err != nil {
		t.Fatalf("first ohlcv upsert: %v", err)
	}
	if _, err := ohlcvRepo.UpsertBatch(ctx, idMap, bars); err != nil {
		t.Fatalf("second ohlcv upsert: %v", err)
	}
	stats, err := ohlcvRepo.Stats(ctx)
	if err != nil {
		t.Fatalf("ohlcv Stats: %v", err)
	}
	if len(stats.Series) < 2 {
		t.Fatalf("expected separate raw and split series, got %+v", stats.Series)
	}
}
