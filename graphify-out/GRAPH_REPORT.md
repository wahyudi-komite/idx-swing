# Graph Report - idx-swing  (2026-12-21)

## Corpus Check
- 87 files · ~69,432 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 9 file(s) not represented in the graph (top: .service 3, (none) 2, .timer 2)

## Summary
- 879 nodes · 2636 edges · 38 communities (31 shown, 7 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 323 edges (avg confidence: 0.81)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `bf918bef`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- main.go
- Server
- .SyncDailyBars
- runBacktest
- with
- StrategyConfig
- context.Context
- DashboardView.svelte
- RunRecord
- notify/repository.go
- testing.T
- package.json
- Calendar
- fakeSyncRepo
- CandleChart.svelte
- IDX Penny Stock Swing Scanner
- ResilientClient
- BacktestView.svelte
- indicators.go
- compilerOptions
- .List
- App.svelte
- types.ts
- CandidateView.svelte
- ScannerView.svelte
- 2. Completed Milestones
- README.md
- Stats
- VPS Deployment & Operations Runbook
- Strategy Indicators, Scoring & Backtest Specification
- backup-db.sh
- restore-db.sh
- run-scheduled.sh
- github.com/wahyudi-komite/idx-swing/backend
- IDX Penny Stock Swing Scanner
- Security Review & Hardening Checklist (Phase 5)
- Anti-Slop Audit #001 (2026-12-19)
- marketdata/README.md

## God Nodes (most connected - your core abstractions)
1. `Fixed` - 32 edges
2. `Server` - 30 edges
3. `runBacktest()` - 22 edges
4. `RunRecord` - 22 edges
5. `FromInt()` - 22 edges
6. `writeJSON()` - 20 edges
7. `Compute()` - 20 edges
8. `runServe()` - 19 edges
9. `Calendar` - 19 edges
10. `ResilientClient` - 19 edges

## Surprising Connections (you probably didn't know these)
- `Phase 5 — Production Hardening` --references--> `AdminAuth()`  [INFERRED]
  docs/IMPLEMENTATION_STATUS.md → backend/internal/api/middleware.go
- `3. Exact Verification Commands & Actual Results` --references--> `TestMySQLMigrationsAndIdempotency()`  [INFERRED]
  docs/IMPLEMENTATION_STATUS.md → backend/internal/database/mysql_integration_test.go
- `1. Decimal Precision & IDX Tick-Size Schedule (`internal/decimal`)` --references--> `IDXTickSize()`  [INFERRED]
  docs/STRATEGY_INDICATORS.md → backend/internal/decimal/decimal.go
- `Phase 1 — Data Foundation` --references--> `ResilientClient`  [INFERRED]
  docs/IMPLEMENTATION_STATUS.md → backend/internal/marketdata/httpclient.go
- `Phase 1 Acceptance Criteria` --references--> `ResilientClient`  [INFERRED]
  docs/PHASE1_ACCEPTANCE.md → backend/internal/marketdata/httpclient.go

## Import Cycles
- None detected.

## Communities (38 total, 7 thin omitted)

### Community 0 - "main.go"
Cohesion: 0.13
Nodes (8): splitSQLStatements(), TestEmbeddedMigrationsAreParseable(), TestSplitSQLStatements(), ComponentScores, EvidenceItem, ScoreOutcome, chartResponse, instrumentSeed

### Community 1 - "Server"
Cohesion: 0.07
Nodes (34): Dependencies, ipWindow, RateLimiter, Server, AdminAuth(), clientIP(), MaxBodyBytes(), NewRateLimiter() (+26 more)

### Community 2 - ".SyncDailyBars"
Cohesion: 0.06
Nodes (38): Client, buildProviders(), TestGuardedProvidersRefuseUnverifiedLiveCalls(), New(), TestYahooDailyBarsHandles404AsEmpty(), TestYahooListIDXInstruments(), NormalizeSymbol(), TestNormalizeSymbol() (+30 more)

### Community 3 - "runBacktest"
Cohesion: 0.09
Nodes (35): main(), runBacktest(), runMigrate(), runScan(), runServe(), runSync(), NewMySQLRepository(), LoadFromDB() (+27 more)

### Community 4 - "with"
Cohesion: 0.06
Nodes (43): defaults, name, runs-on, steps, run, MYSQL_DATABASE, MYSQL_PASSWORD, MYSQL_ROOT_PASSWORD (+35 more)

### Community 5 - "StrategyConfig"
Cohesion: 0.16
Nodes (5): scanResultRows(), MySQLRepository, Repository, RunOptions, StrategyConfig

### Community 6 - "context.Context"
Cohesion: 0.15
Nodes (3): scanIndicatorBars(), Bar, MySQLRepository

### Community 7 - "DashboardView.svelte"
Cohesion: 0.10
Nodes (21): badgeClass(), formatIDR(), formatNumber(), formatPct(), formatTimestamp(), DashboardPayload, DataHealth, SettingsPayload (+13 more)

### Community 8 - "RunRecord"
Cohesion: 0.08
Nodes (21): stubBTRepo, triggerBacktestRequest, avgFloat(), BuildWalkForwardReport(), ComputeMetrics(), computeSliceMetrics(), medianFloat(), round2() (+13 more)

### Community 9 - "notify/repository.go"
Cohesion: 0.26
Nodes (5): truncate(), fakeNotifRepo, MySQLRepository, NotificationLog, Repository

### Community 10 - "testing.T"
Cohesion: 0.05
Nodes (43): fixedPtr(), strPtr(), WriteTradesCSV(), TestRunBacktestWalkForwardAndCSVExport(), TestSimulateTradeConservativeExecutionRules(), nullFixedVal(), parseNullFixed(), TestCalendarHolidaysAndSessions() (+35 more)

### Community 11 - "package.json"
Cohesion: 0.11
Nodes (22): dependencies, lightweight-charts@^5.4.0, devDependencies, svelte@^5.0.0, svelte-check@^4.0.0, @sveltejs/vite-plugin-svelte@^5.0.0, typescript@^5.7.0, vite@^6.0.0 (+14 more)

### Community 12 - "Calendar"
Cohesion: 0.18
Nodes (9): Run(), NormalizeDate(), EvaluateUniverse(), EvaluateHardFilters(), TickerSeries, Calendar, FilterOutcome, RejectionReason (+1 more)

### Community 13 - "fakeSyncRepo"
Cohesion: 0.27
Nodes (4): stubSyncRepo, fakeSyncRepo, ProviderHealth, SyncLog

### Community 14 - "CandleChart.svelte"
Cohesion: 0.18
Nodes (15): cleanup(), priceEl, Props, renderCharts(), rsiEl, { series, support20 = null, resistance20 = null, theme = 'dark' }, cleanup(), container (+7 more)

### Community 15 - "IDX Penny Stock Swing Scanner"
Cohesion: 0.05
Nodes (41): 10. Non-functional requirements, 11. Deployment, 12. Milestones and definition of done, 13. Complete product acceptance criteria, 14. Instructions for Antigravity / AI coding agent, 1. Product vision, 2. Users and use cases, 3. Scope (+33 more)

### Community 16 - "ResilientClient"
Cohesion: 0.22
Nodes (9): NewResilientClient(), parseRetryAfter(), sleepWithContext(), TestResilientClientDoesNotRetry401(), TestResilientClientRedactsSecretsInErrors(), TestResilientClientRetries429And5xxOnly(), MarketDataConfig, HTTPClientOptions (+1 more)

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
Cohesion: 0.31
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

### Community 25 - "2. Completed Milestones"
Cohesion: 0.17
Nodes (11): 1. Baseline Repository Audit (Before Changes), 2. Completed Milestones, 3. Exact Verification Commands & Actual Results, 4. Remaining External Blockers (Evidence-Based — Cannot Fabricate), 5. Next Concrete Action, Implementation Status, Phase 1 — Data Foundation, Phase 2 — Scanner Engine (+3 more)

### Community 27 - "Stats"
Cohesion: 0.33
Nodes (5): DataHealthResponse, ProviderSummary, stubOHLCVRepo, SeriesStat, Stats

### Community 28 - "VPS Deployment & Operations Runbook"
Cohesion: 0.25
Nodes (8): 1. Standard Production Paths, 2. Database Provisioning (MySQL 8), 3. Build Production Artifacts, 4. Deploy & Migrate, 5. Production Smoke Test, 6. Controlled Manual Sync & Scan (Only After Provider Verification), 7. Backup, Restore & Rollback, VPS Deployment & Operations Runbook

### Community 29 - "Strategy Indicators, Scoring & Backtest Specification"
Cohesion: 0.29
Nodes (7): 1. Decimal Precision & IDX Tick-Size Schedule (`internal/decimal`), 2. Point-in-Time Guarantee & No-Trade Handling, 3. Technical Indicators (`internal/indicators`), 4. Hard Eligibility & Risk Filters (`internal/scanner/filters.go`), 5. Deterministic Weighted Scoring (`internal/scanner/score.go`), 6. Conservative Backtest Conventions (`internal/backtest`), Strategy Indicators, Scoring & Backtest Specification

### Community 34 - "IDX Penny Stock Swing Scanner"
Cohesion: 0.33
Nodes (6): Approved stack, CLI commands, IDX Penny Stock Swing Scanner, Implemented Phases, Local development & verification, Project documentation

### Community 35 - "Security Review & Hardening Checklist (Phase 5)"
Cohesion: 0.40
Nodes (4): 1. Secret Management, 2. Database & SQL Safety, 4. Residual Operational Responsibilities (Before Going Live), Security Review & Hardening Checklist (Phase 5)

## Knowledge Gaps
- **3 isolated node(s):** `github.com/wahyudi-komite/idx-swing/backend`, `MYSQL_PWD`, `MYSQL_PWD`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 225 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **7 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `ResilientClient` connect `ResilientClient` to `main.go`, `Server`, `.SyncDailyBars`, `runBacktest`, `context.Context`, `2. Completed Milestones`, `README.md`, `Security Review & Hardening Checklist (Phase 5)`?**
  _High betweenness centrality (0.074) - this node is a cross-community bridge._
- **What connects `github.com/wahyudi-komite/idx-swing/backend`, `MYSQL_PWD`, `MYSQL_PWD` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.13499064421277734 - nodes in this community are weakly interconnected._
- **Why does `IDX Penny Stock Swing Scanner` connect `IDX Penny Stock Swing Scanner` to `README.md`?**
  _High betweenness centrality (0.066) - this node is a cross-community bridge._
- **Should `Server` be split into smaller, more focused modules?**
  _Cohesion score 0.07326007326007326 - nodes in this community are weakly interconnected._
- **Why does `Phase 1 Acceptance Criteria` connect `README.md` to `ResilientClient`?**
  _High betweenness centrality (0.057) - this node is a cross-community bridge._
- **Should `.SyncDailyBars` be split into smaller, more focused modules?**
  _Cohesion score 0.058496853017400964 - nodes in this community are weakly interconnected._