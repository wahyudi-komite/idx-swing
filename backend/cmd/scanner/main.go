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

	"github.com/wahyudi-komite/idx-swing/backend/internal/api"
	"github.com/wahyudi-komite/idx-swing/backend/internal/backtest"
	"github.com/wahyudi-komite/idx-swing/backend/internal/calendar"
	"github.com/wahyudi-komite/idx-swing/backend/internal/config"
	"github.com/wahyudi-komite/idx-swing/backend/internal/database"
	"github.com/wahyudi-komite/idx-swing/backend/internal/health"
	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata/providers/apicoid"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata/providers/datacedar"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata/providers/yahoo"
	"github.com/wahyudi-komite/idx-swing/backend/internal/notify"
	"github.com/wahyudi-komite/idx-swing/backend/internal/ohlcv"
	"github.com/wahyudi-komite/idx-swing/backend/internal/scanner"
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
		ver := "1.0.0"
		if err == nil {
			ver = cfg.Version
		}
		fmt.Printf("idx-scanner %s (Go + Chi + MySQL 8 | Phases 1-5)\n", ver)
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
	case "scan":
		if err := runScan(cfg, logger, args); err != nil {
			logger.Error("scan failed", "error", cfg.Redact(err.Error()))
			os.Exit(1)
		}
	case "backtest":
		if err := runBacktest(cfg, logger, args); err != nil {
			logger.Error("backtest failed", "error", cfg.Redact(err.Error()))
			os.Exit(1)
		}
	default:
		logger.Error("unknown command; use serve, migrate, sync, scan, backtest, or version", "command", command)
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

	yh := yahoo.New(cfg.MarketData.YahooBaseURL, cfg.MarketData.YahooInstrumentsFile, httpClient)
	dc := datacedar.New(cfg.MarketData.DataCedarBaseURL, cfg.MarketData.DataCedarAPIKey, httpClient)
	ac := apicoid.New(cfg.MarketData.APICoIDBaseURL, cfg.MarketData.APICoIDAPIKey, httpClient)

	list := []marketdata.Provider{yh, dc, ac}
	byName := map[string]marketdata.Provider{
		yh.Name(): yh,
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
	scannerRepo := scanner.NewMySQLRepository(db)
	btRepo := backtest.NewMySQLRepository(db)
	notifRepo := notify.NewMySQLRepository(db)

	cal := calendar.New(nil, cfg.Location)
	calCtx, calCancel := context.WithTimeout(context.Background(), 2*time.Second)
	if loaded, err := calendar.LoadFromDB(calCtx, db, cfg.Location); err == nil {
		cal = loaded
	}
	calCancel()

	healthSvc := health.NewService(health.ServiceParams{
		PingDB: func(ctx context.Context) error {
			return database.Ping(ctx, db, 2*time.Second)
		},
		Instruments:      instRepo,
		OHLCV:            ohlcvRepo,
		SyncRepo:         syncRepo,
		Providers:        providers,
		Calendar:         cal,
		PrimaryProvider:  cfg.MarketData.Primary,
		FallbackProvider: cfg.MarketData.Fallback,
		Timezone:         cfg.Timezone,
		Location:         cfg.Location,
		Version:          cfg.Version,
	})

	srv := api.NewServer(api.Dependencies{
		Config:       cfg,
		HealthSvc:    healthSvc,
		Instruments:  instRepo,
		OHLCV:        ohlcvRepo,
		SyncRepo:     syncRepo,
		ScannerRepo:  scannerRepo,
		BacktestRepo: btRepo,
		NotifyRepo:   notifRepo,
		Calendar:     cal,
		Logger:       logger,
	})

	server := &http.Server{
		Addr:              cfg.ListenAddr(),
		Handler:           srv.Router(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      25 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("starting HTTP API", "addr", cfg.ListenAddr(), "env", cfg.Env, "timezone", cfg.Timezone, "version", cfg.Version)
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
	providerName := fs.String("provider", cfg.MarketData.Primary, "provider name: yahoo, datacedar, or apicoid")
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

	syncRepo := syncsvc.NewMySQLRepository(db)
	notifSvc := notify.NewTelegramService(cfg.Telegram, notify.NewMySQLRepository(db), cfg.Redact)
	svc := syncsvc.NewService(
		instruments.NewMySQLRepository(db),
		ohlcv.NewMySQLRepository(db),
		syncRepo,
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
			notifSvc.NotifyOperationalAlert(ctx, fmt.Sprintf("sync-inst:%s:%s", prov.Name(), toDate.Format("2006-01-02")), "Instrument Sync Failed", err.Error())
			return err
		}
		logger.Info("instrument sync finished", "provider", summary.Provider, "status", summary.Status, "read", summary.RecordsRead, "inserted", summary.RecordsInserted, "updated", summary.RecordsUpdated)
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
			notifSvc.NotifyOperationalAlert(ctx, fmt.Sprintf("sync-ohlcv:%s:%s", prov.Name(), toDate.Format("2006-01-02")), "OHLCV Sync Failed", err.Error())
			return err
		}
		logger.Info("ohlcv sync finished", "provider", summary.Provider, "status", summary.Status, "read", summary.RecordsRead, "inserted", summary.RecordsInserted, "updated", summary.RecordsUpdated, "rejected", summary.RecordsRejected)
	}
	return nil
}

func runScan(cfg *config.Config, logger *slog.Logger, args []string) error {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	dateStr := fs.String("date", "", "target IDX trading date YYYY-MM-DD (default: latest completed session)")
	providerName := fs.String("provider", cfg.MarketData.Primary, "market data provider series to scan")
	adjType := fs.String("adjustment", marketdata.AdjustmentRaw, "OHLCV adjustment series: raw, split, dividend, all")
	sendNotif := fs.Bool("notify", false, "send Telegram summary & qualifying candidate alerts after successful scan")
	if err := fs.Parse(args); err != nil {
		return err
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

	cal, err := calendar.LoadFromDB(ctx, db, cfg.Location)
	if err != nil {
		cal = calendar.New(nil, cfg.Location)
	}

	scanDate := cal.LatestCompletedSession(time.Now())
	if *dateStr != "" {
		parsed, err := time.Parse("2006-01-02", *dateStr)
		if err != nil {
			return fmt.Errorf("invalid --date: %w", err)
		}
		scanDate = parsed
	}

	scannerRepo := scanner.NewMySQLRepository(db)
	_, stratCfg, err := scannerRepo.GetActiveStrategyConfig(ctx)
	if err != nil {
		return err
	}

	svc := scanner.NewService(
		instruments.NewMySQLRepository(db),
		ohlcv.NewMySQLRepository(db),
		scannerRepo,
		cal,
	)

	run, qualified, err := svc.RunDailyScan(ctx, scanner.RunOptions{
		ScanDate:       scanDate,
		Provider:       *providerName,
		AdjustmentType: *adjType,
		Config:         stratCfg,
	})
	if err != nil {
		return err
	}

	logger.Info("daily scan completed",
		"run_id", run.ID,
		"scan_date", run.ScanDate,
		"universe", run.UniverseCount,
		"eligible", run.EligibleCount,
		"qualified", run.QualifiedCount,
	)

	lifeEvents, lifeUpdated, lifeErr := scanner.TrackOpenSignals(ctx, scannerRepo, ohlcv.NewMySQLRepository(db), *providerName, *adjType, scanDate)
	if lifeErr != nil {
		logger.Error("signal lifecycle tracking failed", "error", cfg.Redact(lifeErr.Error()))
	} else {
		logger.Info("signal lifecycle check complete", "updated", lifeUpdated, "events", len(lifeEvents))
	}

	if *sendNotif {
		notifSvc := notify.NewTelegramService(cfg.Telegram, notify.NewMySQLRepository(db), cfg.Redact)
		sent := notifSvc.NotifyScanResult(ctx, run, qualified, stratCfg)
		lifeSent := notifSvc.NotifySignalEvents(ctx, lifeEvents)
		logger.Info("telegram notification dispatch complete", "scan_messages_sent", sent, "lifecycle_messages_sent", lifeSent)
	}
	return nil
}

func runBacktest(cfg *config.Config, logger *slog.Logger, args []string) error {
	fs := flag.NewFlagSet("backtest", flag.ContinueOnError)
	name := fs.String("name", "CLI Backtest", "backtest run name")
	fromStr := fs.String("from", "", "start date YYYY-MM-DD (required)")
	toStr := fs.String("to", "", "end date YYYY-MM-DD (required)")
	providerName := fs.String("provider", cfg.MarketData.Primary, "provider series")
	adjType := fs.String("adjustment", marketdata.AdjustmentRaw, "adjustment type")
	wf := fs.Bool("walk-forward", true, "include chronological train/val/test walk-forward report")
	csvPath := fs.String("csv", "", "optional output path for trades CSV export")
	if err := fs.Parse(args); err != nil {
		return err
	}

	startDt, err := time.Parse("2006-01-02", *fromStr)
	if err != nil {
		return fmt.Errorf("invalid --from date (YYYY-MM-DD required): %w", err)
	}
	endDt, err := time.Parse("2006-01-02", *toStr)
	if err != nil || startDt.After(endDt) {
		return fmt.Errorf("invalid --to date (YYYY-MM-DD >= --from required)")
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

	cal, err := calendar.LoadFromDB(ctx, db, cfg.Location)
	if err != nil {
		cal = calendar.New(nil, cfg.Location)
	}

	instRepo := instruments.NewMySQLRepository(db)
	ohlcvRepo := ohlcv.NewMySQLRepository(db)
	scannerRepo := scanner.NewMySQLRepository(db)
	btRepo := backtest.NewMySQLRepository(db)

	cfgID, stratCfg, err := scannerRepo.GetActiveStrategyConfig(ctx)
	if err != nil {
		return err
	}
	if cfgID == 0 {
		cfgID, err = scannerRepo.EnsureStrategyConfig(ctx, stratCfg, true)
		if err != nil {
			return err
		}
	}

	var allInsts []instruments.Record
	for offset := 0; ; offset += 200 {
		page, _, err := instRepo.List(ctx, instruments.ListFilter{Limit: 200, Offset: offset})
		if err != nil {
			return err
		}
		allInsts = append(allInsts, page...)
		if len(page) < 200 {
			break
		}
	}

	warmupStart := startDt.AddDate(0, 0, -120)
	dataset := make([]backtest.TickerSeries, 0, len(allInsts))
	for _, inst := range allInsts {
		bars, err := ohlcvRepo.ListBarsInRange(ctx, inst.ID, *providerName, *adjType, warmupStart, endDt.AddDate(0, 0, 30))
		if err != nil {
			return err
		}
		if len(bars) > 0 {
			dataset = append(dataset, backtest.TickerSeries{Instrument: inst, Bars: bars})
		}
	}

	costs := backtest.DefaultCostConfig()
	runID, err := btRepo.CreateRun(ctx, backtest.RunRecord{
		Name:             *name,
		StartDate:        *fromStr,
		EndDate:          *toStr,
		Provider:         *providerName,
		AdjustmentType:   *adjType,
		StrategyConfigID: cfgID,
		CostConfig:       costs,
		Status:           "running",
		StartedAt:        time.Now().UTC(),
	})
	if err != nil {
		return err
	}

	res, err := backtest.Run(ctx, dataset, backtest.RunOptions{
		Name:            *name,
		StartDate:       startDt,
		EndDate:         endDt,
		Provider:        *providerName,
		AdjustmentType:  *adjType,
		Strategy:        stratCfg,
		Costs:           costs,
		WalkForwardFold: *wf,
	}, cal)
	if err != nil {
		_ = btRepo.FailRun(ctx, runID, time.Now().UTC(), err.Error())
		return err
	}
	res.ID = runID
	res.StrategyConfigID = cfgID
	if err := btRepo.CompleteRun(ctx, res); err != nil {
		return err
	}

	if *csvPath != "" {
		f, err := os.Create(*csvPath)
		if err != nil {
			return fmt.Errorf("create csv %s: %w", *csvPath, err)
		}
		defer f.Close()
		if err := backtest.WriteTradesCSV(f, res.Trades); err != nil {
			return err
		}
	}

	logger.Info("backtest completed",
		"run_id", res.ID,
		"signals", res.Summary.SignalCount,
		"completed_trades", res.Summary.CompletedTrades,
		"win_rate_pct", res.Summary.WinRatePct,
		"avg_net_return_pct", res.Summary.AvgNetReturnPct,
		"profit_factor", res.Summary.ProfitFactor,
		"max_drawdown_pct", res.Summary.MaxDrawdownPct,
	)
	return nil
}
