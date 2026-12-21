# Graph Report - idx-swing  (2026-12-21)

## Corpus Check
- 89 files · ~71,355 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 9 file(s) not represented in the graph (top: .service 3, (none) 2, .timer 2)

## Summary
- 904 nodes · 2705 edges · 39 communities (32 shown, 7 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 318 edges (avg confidence: 0.81)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `2a623a24`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- main.go
- Server
- .SyncDailyBars
- runBacktest
- with
- time.Time
- context.Context
- DashboardView.svelte
- RunRecord
- notify/repository.go
- Fixed
- package.json
- Calendar
- Repository
- CandleChart.svelte
- IDX Penny Stock Swing Scanner
- testing.T
- BacktestView.svelte
- indicators.go
- compilerOptions
- .List
- App.svelte
- types.ts
- CandidateView.svelte
- ScannerView.svelte
- VPS Deployment & Operations Runbook
- FromInt
- Stats
- EvaluateSignalLifecycle
- IDXTickSize
- backup-db.sh
- restore-db.sh
- run-scheduled.sh
- github.com/wahyudi-komite/idx-swing/backend
- TrackOpenSignals
- WriteTradesCSV
- Anti-Slop Audit #001 (2026-12-19)
- marketdata/README.md
- TestSyncIdempotencySeriesSeparationValidationAndResume

## God Nodes (most connected - your core abstractions)
1. `Fixed` - 33 edges
2. `Server` - 30 edges
3. `FromInt()` - 25 edges
4. `RunRecord` - 22 edges
5. `Bar` - 20 edges
6. `writeJSON()` - 20 edges
7. `Compute()` - 20 edges
8. `runScan()` - 19 edges
9. `StrategyConfig` - 19 edges
10. `ResilientClient` - 19 edges

## Surprising Connections (you probably didn't know these)
- `1. Baseline Repository Audit (Before Changes)` --references--> `DailyBar`  [INFERRED]
  docs/IMPLEMENTATION_STATUS.md → backend/internal/marketdata/provider.go
- `Phase 1 — Data Foundation` --references--> `ResilientClient`  [INFERRED]
  docs/IMPLEMENTATION_STATUS.md → backend/internal/marketdata/httpclient.go
- `Phase 1 Acceptance Criteria` --references--> `ResilientClient`  [INFERRED]
  docs/PHASE1_ACCEPTANCE.md → backend/internal/marketdata/httpclient.go
- `Phase 5 — Production Hardening` --references--> `AdminAuth()`  [INFERRED]
  docs/IMPLEMENTATION_STATUS.md → backend/internal/api/middleware.go
- `1. Decimal Precision & IDX Tick-Size Schedule (`internal/decimal`)` --references--> `IDXTickSize()`  [INFERRED]
  docs/STRATEGY_INDICATORS.md → backend/internal/decimal/decimal.go

## Import Cycles
- None detected.

## Communities (39 total, 7 thin omitted)

### Community 0 - "main.go"
Cohesion: 0.12
Nodes (8): splitSQLStatements(), TestEmbeddedMigrationsAreParseable(), TestSplitSQLStatements(), ComponentScores, EvidenceItem, ScoreOutcome, chartResponse, instrumentSeed

### Community 1 - "Server"
Cohesion: 0.07
Nodes (23): ipWindow, RateLimiter, Server, AdminAuth(), clientIP(), MaxBodyBytes(), NewRateLimiter(), SecurityHeaders() (+15 more)

### Community 2 - ".SyncDailyBars"
Cohesion: 0.05
Nodes (34): Client, TestSettingsNeverLeaksSecretsAndAdminAuthEnforcesToken(), parseRetryAfter(), sleepWithContext(), New(), New(), TestGuardedProvidersRefuseUnverifiedLiveCalls(), TestYahooListIDXInstruments() (+26 more)

### Community 3 - "runBacktest"
Cohesion: 0.09
Nodes (38): buildProviders(), main(), runBacktest(), runMigrate(), runScan(), runServe(), runSync(), NewServer() (+30 more)

### Community 4 - "with"
Cohesion: 0.06
Nodes (43): defaults, name, runs-on, steps, run, MYSQL_DATABASE, MYSQL_PASSWORD, MYSQL_ROOT_PASSWORD (+35 more)

### Community 5 - "time.Time"
Cohesion: 0.18
Nodes (6): scanIndicatorBars(), stubOHLCVRepo, Bar, MySQLRepository, barKey, fakeOHLCVRepo

### Community 6 - "context.Context"
Cohesion: 0.15
Nodes (4): stubSyncRepo, fakeSyncRepo, ProviderHealth, SyncLog

### Community 7 - "DashboardView.svelte"
Cohesion: 0.10
Nodes (21): badgeClass(), formatIDR(), formatNumber(), formatPct(), formatTimestamp(), DashboardPayload, DataHealth, SettingsPayload (+13 more)

### Community 8 - "RunRecord"
Cohesion: 0.09
Nodes (23): stubBTRepo, triggerBacktestRequest, avgFloat(), BuildWalkForwardReport(), ComputeMetrics(), computeSliceMetrics(), medianFloat(), round2() (+15 more)

### Community 9 - "notify/repository.go"
Cohesion: 0.20
Nodes (5): truncate(), fakeNotifRepo, MySQLRepository, NotificationLog, Repository

### Community 10 - "Fixed"
Cohesion: 0.13
Nodes (8): parseNullFixed(), FromFloat(), Parse(), TestArithmetic(), TestParseAndFormat(), nullableString(), parseNullFixed(), Fixed

### Community 11 - "package.json"
Cohesion: 0.11
Nodes (22): dependencies, lightweight-charts@^5.4.0, devDependencies, svelte@^5.0.0, svelte-check@^4.0.0, @sveltejs/vite-plugin-svelte@^5.0.0, typescript@^5.7.0, vite@^6.0.0 (+14 more)

### Community 12 - "Calendar"
Cohesion: 0.18
Nodes (11): Run(), NormalizeDate(), EvaluateUniverse(), EvaluateHardFilters(), buildIdealAccumulationBars(), TestEvaluateUniverseCapsAtFourAndIsDeterministic(), TickerSeries, Calendar (+3 more)

### Community 13 - "Repository"
Cohesion: 0.14
Nodes (20): Dependencies, NewHandler(), TestDataHealthBlocksScanWhenUnverifiedOrEmpty(), TestSystemHealthOKAndDegraded(), writeJSON(), NewService(), NewService(), NewService() (+12 more)

### Community 14 - "CandleChart.svelte"
Cohesion: 0.18
Nodes (15): cleanup(), priceEl, Props, renderCharts(), rsiEl, { series, support20 = null, resistance20 = null, theme = 'dark' }, cleanup(), container (+7 more)

### Community 15 - "IDX Penny Stock Swing Scanner"
Cohesion: 0.05
Nodes (41): 10. Non-functional requirements, 11. Deployment, 12. Milestones and definition of done, 13. Complete product acceptance criteria, 14. Instructions for Antigravity / AI coding agent, 1. Product vision, 2. Users and use cases, 3. Scope (+33 more)

### Community 16 - "testing.T"
Cohesion: 0.21
Nodes (13): TestCalendarHolidaysAndSessions(), almostEqual(), TestHandCalculatedSMAAndWilderRSI(), TestRelativeVolumeCompressionAndHigherLow(), NewResilientClient(), TestResilientClientDoesNotRetry401(), TestResilientClientRedactsSecretsInErrors(), TestResilientClientRetries429And5xxOnly() (+5 more)

### Community 17 - "BacktestView.svelte"
Cohesion: 0.12
Nodes (17): BacktestRun, adminToken, btName, endDate, err, loadDetail(), loading, loadRuns() (+9 more)

### Community 18 - "indicators.go"
Cohesion: 0.16
Nodes (21): Compute(), ComputeSeries(), maxSlice(), mean(), medianFixed(), medianFloat(), minSlice(), ptr() (+13 more)

### Community 19 - "compilerOptions"
Cohesion: 0.12
Nodes (15): compilerOptions, allowImportingTsExtensions, isolatedModules, lib, module, moduleDetection, moduleResolution, noEmit (+7 more)

### Community 20 - ".List"
Cohesion: 0.23
Nodes (5): stubInstRepo, ListFilter, Record, Stats, fakeInstrumentRepo

### Community 21 - "App.svelte"
Cohesion: 0.15
Nodes (10): activeTab, navItems, selectedSymbol, sysHealth, TabId, theme, toggleTheme(), applyTheme() (+2 more)

### Community 22 - "types.ts"
Cohesion: 0.13
Nodes (14): BacktestMetrics, ComponentScores, EvidenceItem, IndicatorSnapshot, InstrumentStats, OHLCVStats, ProviderSummary, RejectionReason (+6 more)

### Community 23 - "CandidateView.svelte"
Cohesion: 0.18
Nodes (12): CandidateDetail, buildPlanMetrics(), detail, entryArea(), err, idxTick(), loading, Props (+4 more)

### Community 24 - "ScannerView.svelte"
Cohesion: 0.14
Nodes (14): ScanResult, ScanRun, activeRun, err, includeRejected, loading, loadResults(), loadRuns() (+6 more)

### Community 25 - "VPS Deployment & Operations Runbook"
Cohesion: 0.05
Nodes (34): 1. Standard Production Paths, 2. Database Provisioning (MySQL 8), 3. Build Production Artifacts, 4. Deploy & Migrate, 5. Production Smoke Test, 6. Controlled Manual Sync & Scan (Only After Provider Verification), 7. Backup, Restore & Rollback, VPS Deployment & Operations Runbook (+26 more)

### Community 26 - "FromInt"
Cohesion: 0.22
Nodes (12): TestRunBacktestWalkForwardAndCSVExport(), TestSimulateTradeConservativeExecutionRules(), FromInt(), TestPersistentDowntrendAndMissingLiquidity(), TestRejectsUnsortedBars(), TestTelegramDeduplicationAndFiltering(), DefaultConfig(), hasReason() (+4 more)

### Community 27 - "Stats"
Cohesion: 0.24
Nodes (6): TestLatestCompletedIDXWeekday(), latestCompletedIDXWeekday(), DataHealthResponse, ProviderSummary, SeriesStat, Stats

### Community 28 - "EvaluateSignalLifecycle"
Cohesion: 0.33
Nodes (9): appendNote(), EvaluateSignalLifecycle(), round2Pct(), barOn(), makeSig(), TestEvaluateSignalLifecycleStopLoss(), TestEvaluateSignalLifecycleTP1ThenExpiry(), TestEvaluateSignalLifecycleTP2() (+1 more)

### Community 29 - "IDXTickSize"
Cohesion: 0.36
Nodes (6): IDXTickSize(), IsValidIDXTick(), RoundDownToIDXTick(), RoundUpToIDXTick(), TestIDXTickSize(), TestRoundToIDXTick()

### Community 35 - "WriteTradesCSV"
Cohesion: 0.40
Nodes (3): fixedPtr(), strPtr(), WriteTradesCSV()

### Community 38 - "TestSyncIdempotencySeriesSeparationValidationAndResume"
Cohesion: 0.60
Nodes (5): newFakeInstrumentRepo(), newFakeOHLCVRepo(), newFakeSyncRepo(), TestSyncFailureSanitizesSecretsAndTracksConsecutiveFailures(), TestSyncIdempotencySeriesSeparationValidationAndResume()

## Knowledge Gaps
- **3 isolated node(s):** `MYSQL_PWD`, `MYSQL_PWD`, `github.com/wahyudi-komite/idx-swing/backend`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 228 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **7 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `ResilientClient` connect `.SyncDailyBars` to `main.go`, `Server`, `runBacktest`, `time.Time`, `testing.T`, `VPS Deployment & Operations Runbook`?**
  _High betweenness centrality (0.074) - this node is a cross-community bridge._
- **What connects `MYSQL_PWD`, `MYSQL_PWD`, `github.com/wahyudi-komite/idx-swing/backend` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.12108461898083217 - nodes in this community are weakly interconnected._
- **Why does `IDX Penny Stock Swing Scanner` connect `IDX Penny Stock Swing Scanner` to `VPS Deployment & Operations Runbook`?**
  _High betweenness centrality (0.064) - this node is a cross-community bridge._
- **Should `Server` be split into smaller, more focused modules?**
  _Cohesion score 0.07256571640133284 - nodes in this community are weakly interconnected._
- **Why does `Phase 1 Acceptance Criteria` connect `VPS Deployment & Operations Runbook` to `.SyncDailyBars`?**
  _High betweenness centrality (0.057) - this node is a cross-community bridge._
- **Should `.SyncDailyBars` be split into smaller, more focused modules?**
  _Cohesion score 0.05333333333333334 - nodes in this community are weakly interconnected._