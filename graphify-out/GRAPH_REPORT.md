# Graph Report - idx-swing  (2026-12-27)

## Corpus Check
- 89 files · ~73,375 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 9 file(s) not represented in the graph (top: .service 3, (none) 2, .timer 2)

## Summary
- 917 nodes · 2725 edges · 41 communities (32 shown, 9 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 320 edges (avg confidence: 0.81)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1e3aaa83`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- main.go
- Server
- TestGuardedProvidersRefuseUnverifiedLiveCalls
- runBacktest
- with
- DashboardView.svelte
- context.Context
- SettingsView.svelte
- StrategyConfig
- RunRecord
- testing.T
- package.json
- Calendar
- ScanResult
- CandleChart.svelte
- IDX Penny Stock Swing Scanner
- time.Time
- BacktestView.svelte
- indicators.go
- compilerOptions
- .SyncDailyBars
- App.svelte
- types.ts
- CandidateView.svelte
- ScannerView.svelte
- VPS Deployment & Operations Runbook
- .List
- Repository
- Instrument
- Stats
- backup-db.sh
- restore-db.sh
- run-scheduled.sh
- github.com/wahyudi-komite/idx-swing/backend
- NewService
- DailyBar
- Anti-Slop Audit #001 (2026-12-19)
- marketdata/README.md
- TrackOpenSignals
- .Status
- Technical Architecture

## God Nodes (most connected - your core abstractions)
1. `Fixed` - 33 edges
2. `Server` - 30 edges
3. `FromInt()` - 25 edges
4. `RunRecord` - 22 edges
5. `Bar` - 20 edges
6. `writeJSON()` - 20 edges
7. `Compute()` - 20 edges
8. `StrategyConfig` - 19 edges
9. `ResilientClient` - 19 edges
10. `Calendar` - 19 edges

## Surprising Connections (you probably didn't know these)
- `Phase 4 — Backtesting and Validation` --references--> `EvaluateUniverse()`  [INFERRED]
  docs/IMPLEMENTATION_STATUS.md → backend/internal/scanner/engine.go
- `1. Baseline Repository Audit (Before Changes)` --references--> `DailyBar`  [INFERRED]
  docs/IMPLEMENTATION_STATUS.md → backend/internal/marketdata/provider.go
- `Phase 1 — Data Foundation` --references--> `ResilientClient`  [INFERRED]
  docs/IMPLEMENTATION_STATUS.md → backend/internal/marketdata/httpclient.go
- `Phase 1 Acceptance Criteria` --references--> `ResilientClient`  [INFERRED]
  docs/PHASE1_ACCEPTANCE.md → backend/internal/marketdata/httpclient.go
- `Phase 5 — Production Hardening` --references--> `AdminAuth()`  [INFERRED]
  docs/IMPLEMENTATION_STATUS.md → backend/internal/api/middleware.go

## Import Cycles
- None detected.

## Communities (41 total, 9 thin omitted)

### Community 0 - "main.go"
Cohesion: 0.11
Nodes (11): splitSQLStatements(), TestEmbeddedMigrationsAreParseable(), TestSplitSQLStatements(), clamp01(), round2(), ScoreCandidate(), ComponentScores, EvidenceItem (+3 more)

### Community 1 - "Server"
Cohesion: 0.12
Nodes (15): ipWindow, RateLimiter, Server, AdminAuth(), clientIP(), MaxBodyBytes(), NewRateLimiter(), SecurityHeaders() (+7 more)

### Community 2 - "TestGuardedProvidersRefuseUnverifiedLiveCalls"
Cohesion: 0.15
Nodes (11): Client, TestSettingsNeverLeaksSecretsAndAdminAuthEnforcesToken(), TestDataHealthBlocksScanWhenUnverifiedOrEmpty(), New(), New(), TestGuardedProvidersRefuseUnverifiedLiveCalls(), Client, 1. Secret Management (+3 more)

### Community 3 - "runBacktest"
Cohesion: 0.10
Nodes (38): Dependencies, buildProviders(), main(), runBacktest(), runMigrate(), runScan(), runServe(), runSync() (+30 more)

### Community 4 - "with"
Cohesion: 0.06
Nodes (43): defaults, name, runs-on, steps, run, MYSQL_DATABASE, MYSQL_PASSWORD, MYSQL_ROOT_PASSWORD (+35 more)

### Community 5 - "DashboardView.svelte"
Cohesion: 0.15
Nodes (10): DashboardPayload, SignalRecord, data, err, filteredSignals, loading, { onSelectSymbol, onNavigate }, Props (+2 more)

### Community 6 - "context.Context"
Cohesion: 0.13
Nodes (5): stubSyncRepo, fakeSyncRepo, MySQLRepository, ProviderHealth, SyncLog

### Community 7 - "SettingsView.svelte"
Cohesion: 0.22
Nodes (5): SettingsPayload, err, loading, settings, svelte

### Community 8 - "StrategyConfig"
Cohesion: 0.16
Nodes (5): scanResultRows(), MySQLRepository, Repository, RunOptions, StrategyConfig

### Community 9 - "RunRecord"
Cohesion: 0.08
Nodes (24): stubBTRepo, triggerBacktestRequest, avgFloat(), BuildWalkForwardReport(), ComputeMetrics(), computeSliceMetrics(), medianFloat(), round2() (+16 more)

### Community 10 - "testing.T"
Cohesion: 0.05
Nodes (45): parseNullFixed(), TestCalendarHolidaysAndSessions(), FromFloat(), FromInt(), IDXTickSize(), IsValidIDXTick(), Parse(), RoundDownToIDXTick() (+37 more)

### Community 11 - "package.json"
Cohesion: 0.11
Nodes (22): dependencies, lightweight-charts@^5.4.0, devDependencies, svelte@^5.0.0, svelte-check@^4.0.0, @sveltejs/vite-plugin-svelte@^5.0.0, typescript@^5.7.0, vite@^6.0.0 (+14 more)

### Community 12 - "Calendar"
Cohesion: 0.13
Nodes (15): Run(), TestRunBacktestWalkForwardAndCSVExport(), DefaultCostConfig(), NormalizeDate(), DefaultConfig(), EvaluateUniverse(), EvaluateHardFilters(), hasReason() (+7 more)

### Community 13 - "ScanResult"
Cohesion: 0.09
Nodes (18): truncate(), formatCandidateAlert(), formatLifecycleEvent(), formatScanSummary(), NewTelegramService(), newFakeNotifRepo(), TestTelegramDeduplicationAndFiltering(), TestTelegramRedactsBotTokenOnFailure() (+10 more)

### Community 14 - "CandleChart.svelte"
Cohesion: 0.15
Nodes (17): cleanup(), priceEl, Props, renderCharts(), rsiEl, { series, support20 = null, resistance20 = null, theme = 'dark' }, cleanup(), container (+9 more)

### Community 15 - "IDX Penny Stock Swing Scanner"
Cohesion: 0.05
Nodes (41): 10. Non-functional requirements, 11. Deployment, 12. Milestones and definition of done, 13. Complete product acceptance criteria, 14. Instructions for Antigravity / AI coding agent, 1. Product vision, 2. Users and use cases, 3. Scope (+33 more)

### Community 16 - "time.Time"
Cohesion: 0.23
Nodes (6): scanIndicatorBars(), buildIdealAccumulationBars(), Bar, MySQLRepository, barKey, fakeOHLCVRepo

### Community 17 - "BacktestView.svelte"
Cohesion: 0.12
Nodes (17): BacktestRun, adminToken, btName, endDate, err, loadDetail(), loading, loadRuns() (+9 more)

### Community 18 - "indicators.go"
Cohesion: 0.30
Nodes (16): Compute(), ComputeSeries(), maxSlice(), mean(), medianFixed(), medianFloat(), minSlice(), ptr() (+8 more)

### Community 19 - "compilerOptions"
Cohesion: 0.12
Nodes (15): compilerOptions, allowImportingTsExtensions, isolatedModules, lib, module, moduleDetection, moduleResolution, noEmit (+7 more)

### Community 20 - ".SyncDailyBars"
Cohesion: 0.17
Nodes (9): NormalizeSymbol(), TestNormalizeSymbol(), TestValidateBar(), ValidateAdjustmentType(), ValidateBar(), ValidateInstrument(), DailySyncOptions, RunSummary (+1 more)

### Community 21 - "App.svelte"
Cohesion: 0.14
Nodes (16): activeTab, navItems, selectedSymbol, sysHealth, TabId, theme, themeOrder, themePref (+8 more)

### Community 22 - "types.ts"
Cohesion: 0.09
Nodes (21): formatNumber(), BacktestMetrics, CandidateDetail, ComponentScores, DataHealth, EvidenceItem, IndicatorSnapshot, InstrumentStats (+13 more)

### Community 23 - "CandidateView.svelte"
Cohesion: 0.17
Nodes (14): badgeClass(), formatIDR(), formatPct(), formatTimestamp(), buildPlanMetrics(), detail, entryArea(), err (+6 more)

### Community 24 - "ScannerView.svelte"
Cohesion: 0.14
Nodes (14): ScanResult, ScanRun, activeRun, err, includeRejected, loading, loadResults(), loadRuns() (+6 more)

### Community 25 - "VPS Deployment & Operations Runbook"
Cohesion: 0.05
Nodes (34): 1. Standard Production Paths, 2. Database Provisioning (MySQL 8), 3. Build Production Artifacts, 4. Deploy & Migrate, 5. Production Smoke Test, 6. Controlled Manual Sync & Scan (Only After Provider Verification), 7. Backup, Restore & Rollback, VPS Deployment & Operations Runbook (+26 more)

### Community 26 - ".List"
Cohesion: 0.23
Nodes (5): stubInstRepo, ListFilter, Record, Stats, fakeInstrumentRepo

### Community 27 - "Repository"
Cohesion: 0.26
Nodes (12): NewHandler(), TestSystemHealthOKAndDegraded(), NewService(), NewService(), DBPinger, Service, ServiceParams, Repository (+4 more)

### Community 28 - "Instrument"
Cohesion: 0.36
Nodes (3): UpsertResult, Instrument, fakeProvider

### Community 29 - "Stats"
Cohesion: 0.29
Nodes (5): DataHealthResponse, ProviderSummary, stubOHLCVRepo, SeriesStat, Stats

### Community 34 - "NewService"
Cohesion: 0.36
Nodes (8): NewService(), newFakeInstrumentRepo(), newFakeOHLCVRepo(), newFakeSyncRepo(), TestSyncFailureSanitizesSecretsAndTracksConsecutiveFailures(), TestSyncIdempotencySeriesSeparationValidationAndResume(), Redactor, Service

### Community 40 - "Technical Architecture"
Cohesion: 0.33
Nodes (6): Backend modules (`backend/internal/`), Data source policy, Frontend (`frontend/`), Request flow, Runtime, Technical Architecture

## Knowledge Gaps
- **3 isolated node(s):** `MYSQL_PWD`, `MYSQL_PWD`, `github.com/wahyudi-komite/idx-swing/backend`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 233 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **9 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `ResilientClient` connect `testing.T` to `main.go`, `Server`, `TestGuardedProvidersRefuseUnverifiedLiveCalls`, `ScanResult`, `time.Time`, `.SyncDailyBars`, `VPS Deployment & Operations Runbook`?**
  _High betweenness centrality (0.072) - this node is a cross-community bridge._
- **What connects `MYSQL_PWD`, `MYSQL_PWD`, `github.com/wahyudi-komite/idx-swing/backend` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.11403508771929824 - nodes in this community are weakly interconnected._
- **Why does `IDX Penny Stock Swing Scanner` connect `IDX Penny Stock Swing Scanner` to `VPS Deployment & Operations Runbook`?**
  _High betweenness centrality (0.063) - this node is a cross-community bridge._
- **Should `Server` be split into smaller, more focused modules?**
  _Cohesion score 0.1192156862745098 - nodes in this community are weakly interconnected._
- **Why does `Phase 1 Acceptance Criteria` connect `VPS Deployment & Operations Runbook` to `testing.T`?**
  _High betweenness centrality (0.055) - this node is a cross-community bridge._
- **Should `runBacktest` be split into smaller, more focused modules?**
  _Cohesion score 0.09647058823529411 - nodes in this community are weakly interconnected._