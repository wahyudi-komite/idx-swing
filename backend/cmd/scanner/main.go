package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/config"
	"github.com/wahyudi-komite/idx-swing/backend/internal/database"
	"github.com/wahyudi-komite/idx-swing/backend/internal/health"
	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata/providers/apicoid"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata/providers/datacedar"
	"github.com/wahyudi-komite/idx-swing/backend/internal/ohlcv"
	syncsvc "github.com/wahyudi-komite/idx-swing/backend/internal/sync"
	"github.com/wahyudi-komite/idx-swing/backend/migrations"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	command := "serve"
	var args []string
	if len(os.Args) > 1 {
		command = os.Args[1]
		args = os.Args[2:]
	}

	if command == "version" {
		cfg, err := config.Load()
		ver := "0.1.0-phase1"
		if err == nil {
			ver = cfg.Version
		}
		fmt.Printf("idx-scanner %s (Go + Chi + MySQL 8)\n", ver)
		return
	}

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	switch command {
	case "serve":
		if err := runServe(cfg, logger); err != nil {
			logger.Error("serve exited with error", "error", cfg.Redact(err.Error()))
			os.Exit(1)
		}
	case "migrate":
		if err := runMigrate(cfg, logger); err != nil {
			logger.Error("migrate failed", "error", cfg.Redact(err.Error()))
			os.Exit(1)
		}
	case "sync":
		if err := runSync(cfg, logger, args); err != nil {
			logger.Error("sync failed", "error", cfg.Redact(err.Error()))
			os.Exit(1)
		}
	default:
		logger.Error("unknown command; use serve, migrate, sync, or version", "command", command)
		os.Exit(2)
	}
}

func buildProviders(cfg *config.Config) ([]marketdata.Provider, map[string]marketdata.Provider) {
	httpClient := marketdata.NewResilientClient(marketdata.HTTPClientOptions{
		Timeout:      cfg.MarketData.RequestTimeout,
		MaxRetries:   cfg.MarketData.MaxRetries,
		RateLimitRPS: cfg.MarketData.RateLimitRPS,
		Secrets:      cfg.Secrets(),
	})

	dc := datacedar.New(cfg.MarketData.DataCedarBaseURL, cfg.MarketData.DataCedarAPIKey, httpClient)
	ac := apicoid.New(cfg.MarketData.APICoIDBaseURL, cfg.MarketData.APICoIDAPIKey, httpClient)

	list := []marketdata.Provider{dc, ac}
	byName := map[string]marketdata.Provider{
		dc.Name(): dc,
		ac.Name(): ac,
	}
	return list, byName
}

func runServe(cfg *config.Config, logger *slog.Logger) error {
	db, err := database.Open(cfg.DB)
	if err != nil {
		return err
	}
	defer db.Close()

	providers, _ := buildProviders(cfg)
	instRepo := instruments.NewMySQLRepository(db)
	ohlcvRepo := ohlcv.NewMySQLRepository(db)
	syncRepo := syncsvc.NewMySQLRepository(db)

	healthSvc := health.NewService(health.ServiceParams{
		PingDB: func(ctx context.Context) error {
			return database.Ping(ctx, db, 2*time.Second)
		},
		Instruments:      instRepo,
		OHLCV:            ohlcvRepo,
		SyncRepo:         syncRepo,
		Providers:        providers,
		PrimaryProvider:  cfg.MarketData.Primary,
		FallbackProvider: cfg.MarketData.Fallback,
		Timezone:         cfg.Timezone,
		Location:         cfg.Location,
		Version:          cfg.Version,
	})
	handler := health.NewHandler(healthSvc, instRepo, syncRepo, logger)

	server := &http.Server{
		Addr:              cfg.ListenAddr(),
		Handler:           handler.Router(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("starting HTTP API", "addr", cfg.ListenAddr(), "env", cfg.Env, "timezone", cfg.Timezone)
		errCh <- server.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-stop:
		logger.Info("received signal; shutting down", "signal", sig.String())
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(ctx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func runMigrate(cfg *config.Config, logger *slog.Logger) error {
	db, err := database.Open(cfg.DB)
	if err != nil {
		return err
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := database.Ping(ctx, db, 5*time.Second); err != nil {
		return fmt.Errorf("connect mysql: %w", err)
	}

	applied, err := database.Migrate(ctx, db, migrations.FS)
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		logger.Info("migrations up to date")
	} else {
		logger.Info("applied migrations", "versions", applied)
	}
	return nil
}

func runSync(cfg *config.Config, logger *slog.Logger, args []string) error {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	syncType := fs.String("type", "all", "sync type: all, instruments, or ohlcv")
	providerName := fs.String("provider", cfg.MarketData.Primary, "provider name: datacedar or apicoid")
	adjType := fs.String("adjustment", marketdata.AdjustmentRaw, "OHLCV adjustment type: raw, split, dividend, all")
	fromStr := fs.String("from", "", "start date YYYY-MM-DD (default: 30 days ago)")
	toStr := fs.String("to", "", "end date YYYY-MM-DD (default: today Asia/Jakarta)")
	symbolsCSV := fs.String("symbols", "", "optional comma-separated ticker filter")
	resume := fs.Bool("resume", true, "resume per symbol from latest stored trading_date")
	if err := fs.Parse(args); err != nil {
		return err
	}

	_, byName := buildProviders(cfg)
	prov, ok := byName[strings.ToLower(strings.TrimSpace(*providerName))]
	if !ok {
		return fmt.Errorf("unknown provider %q", *providerName)
	}
	if !prov.ContractVerified() {
		st := prov.Status()
		return fmt.Errorf("provider %q cannot run live sync yet (configured=%v, contract_verified=%v): %s",
			st.Name, st.Configured, st.ContractVerified, st.Notes)
	}

	db, err := database.Open(cfg.DB)
	if err != nil {
		return err
	}
	defer db.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := database.Ping(ctx, db, 5*time.Second); err != nil {
		return fmt.Errorf("connect mysql: %w", err)
	}

	svc := syncsvc.NewService(
		instruments.NewMySQLRepository(db),
		ohlcv.NewMySQLRepository(db),
		syncsvc.NewMySQLRepository(db),
		cfg.MarketData.SyncBatchSize,
		cfg.Redact,
	)

	nowLocal := time.Now().In(cfg.Location)
	toDate := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, time.UTC)
	if *toStr != "" {
		parsed, err := time.Parse("2006-01-02", *toStr)
		if err != nil {
			return fmt.Errorf("invalid --to date: %w", err)
		}
		toDate = parsed
	}
	fromDate := toDate.AddDate(0, 0, -30)
	if *fromStr != "" {
		parsed, err := time.Parse("2006-01-02", *fromStr)
		if err != nil {
			return fmt.Errorf("invalid --from date: %w", err)
		}
		fromDate = parsed
	}

	var symbols []string
	if strings.TrimSpace(*symbolsCSV) != "" {
		for _, part := range strings.Split(*symbolsCSV, ",") {
			if s := strings.TrimSpace(part); s != "" {
				symbols = append(symbols, s)
			}
		}
	}

	if *syncType == "all" || *syncType == "instruments" {
		summary, err := svc.SyncInstruments(ctx, prov)
		if err != nil {
			return err
		}
		logger.Info("instrument sync finished",
			"provider", summary.Provider,
			"status", summary.Status,
			"read", summary.RecordsRead,
			"inserted", summary.RecordsInserted,
			"updated", summary.RecordsUpdated,
			"rejected", summary.RecordsRejected,
		)
	}

	if *syncType == "all" || *syncType == "ohlcv" {
		summary, err := svc.SyncDailyBars(ctx, prov, syncsvc.DailySyncOptions{
			Symbols:        symbols,
			From:           fromDate,
			To:             toDate,
			AdjustmentType: *adjType,
			Resume:         *resume,
		})
		if err != nil {
			return err
		}
		logger.Info("ohlcv sync finished",
			"provider", summary.Provider,
			"status", summary.Status,
			"read", summary.RecordsRead,
			"inserted", summary.RecordsInserted,
			"updated", summary.RecordsUpdated,
			"rejected", summary.RecordsRejected,
			"symbols_failed", summary.SymbolsFailed,
		)
	}

	return nil
}
