# Graph Report - idx-swing  (2026-12-21)

## Corpus Check
- 88 files · ~69,432 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 9 file(s) not represented in the graph (top: .service 3, .timer 2, .example 1)

## Summary
- 780 nodes · 2524 edges · 34 communities (30 shown, 4 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 307 edges (avg confidence: 0.8)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)
- Community 0
- Community 1
- Community 2
- Community 3
- Community 4
- Community 5
- Community 6
- Community 7
- Community 8
- Community 9
- Community 10
- Community 11
- Community 12
- Community 13
- Community 14
- Community 15
- Community 16
- Community 17
- Community 18
- Community 19
- Community 20
- Community 21
- Community 22
- Community 23
- Community 24
- Community 25
- Community 26
- Community 27
- Community 28
- Community 29
- Community 30
- Community 31
- Community 32
- Community 33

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
10. `StrategyConfig` - 19 edges

## Surprising Connections (you probably didn't know these)
- `TestSettingsNeverLeaksSecretsAndAdminAuthEnforcesToken()` --calls--> `NewServer()`  [INFERRED]
  backend/internal/api/server_test.go → backend/internal/api/server.go
- `TestRunBacktestWalkForwardAndCSVExport()` --calls--> `WriteTradesCSV()`  [INFERRED]
  backend/internal/backtest/engine_test.go → backend/internal/backtest/csv.go
- `TestSimulateTradeConservativeExecutionRules()` --calls--> `SimulateTrade()`  [INFERRED]
  backend/internal/backtest/engine_test.go → backend/internal/backtest/engine.go
- `Run()` --calls--> `DefaultCostConfig()`  [INFERRED]
  backend/internal/backtest/engine.go → backend/internal/backtest/types.go
- `TestRunBacktestWalkForwardAndCSVExport()` --calls--> `Run()`  [INFERRED]
  backend/internal/backtest/engine_test.go → backend/internal/backtest/engine.go

## Import Cycles
- None detected.

## Communities (34 total, 4 thin omitted)

### Community 0 - "Community 0"
Cohesion: 0.13
Nodes (11): splitSQLStatements(), TestEmbeddedMigrationsAreParseable(), TestSplitSQLStatements(), clamp01(), round2(), ScoreCandidate(), ComponentScores, EvidenceItem (+3 more)

### Community 1 - "Community 1"
Cohesion: 0.08
Nodes (17): ipWindow, RateLimiter, Server, AdminAuth(), clientIP(), MaxBodyBytes(), NewRateLimiter(), SecurityHeaders() (+9 more)

### Community 2 - "Community 2"
Cohesion: 0.07
Nodes (26): Client, TestGuardedProvidersRefuseUnverifiedLiveCalls(), TestYahooListIDXInstruments(), NormalizeSymbol(), TestNormalizeSymbol(), ValidateAdjustmentType(), ValidateBar(), ValidateInstrument() (+18 more)

### Community 3 - "Community 3"
Cohesion: 0.11
Nodes (35): Dependencies, buildProviders(), main(), runBacktest(), runMigrate(), runScan(), runServe(), runSync() (+27 more)

### Community 4 - "Community 4"
Cohesion: 0.06
Nodes (43): defaults, name, runs-on, steps, run, MYSQL_DATABASE, MYSQL_PASSWORD, MYSQL_ROOT_PASSWORD (+35 more)

### Community 5 - "Community 5"
Cohesion: 0.09
Nodes (22): triggerBacktestRequest, avgFloat(), BuildWalkForwardReport(), ComputeMetrics(), computeSliceMetrics(), medianFloat(), round2(), round4() (+14 more)

### Community 6 - "Community 6"
Cohesion: 0.13
Nodes (4): scanIndicatorBars(), Bar, MySQLRepository, MySQLRepository

### Community 7 - "Community 7"
Cohesion: 0.10
Nodes (21): badgeClass(), formatIDR(), formatNumber(), formatPct(), formatTimestamp(), DashboardPayload, DataHealth, SettingsPayload (+13 more)

### Community 8 - "Community 8"
Cohesion: 0.19
Nodes (8): stubBTRepo, scanRunRow(), CoverageDisclosure, EquityPoint, MySQLRepository, Repository, RunRecord, SimulatedTrade

### Community 9 - "Community 9"
Cohesion: 0.14
Nodes (10): truncate(), NewTelegramService(), newFakeNotifRepo(), TestTelegramRedactsBotTokenOnFailure(), TelegramConfig, fakeNotifRepo, MySQLRepository, NotificationLog (+2 more)

### Community 10 - "Community 10"
Cohesion: 0.10
Nodes (9): nullFixedVal(), parseNullFixed(), Parse(), TestArithmetic(), TestParseAndFormat(), nullableString(), parseNullFixed(), Fixed (+1 more)

### Community 11 - "Community 11"
Cohesion: 0.11
Nodes (22): dependencies, lightweight-charts@^5.4.0, devDependencies, svelte@^5.0.0, svelte-check@^4.0.0, @sveltejs/vite-plugin-svelte@^5.0.0, typescript@^5.7.0, vite@^6.0.0 (+14 more)

### Community 12 - "Community 12"
Cohesion: 0.15
Nodes (10): Run(), NormalizeDate(), EvaluateUniverse(), EvaluateHardFilters(), TickerSeries, Calendar, FilterOutcome, RejectionReason (+2 more)

### Community 13 - "Community 13"
Cohesion: 0.19
Nodes (8): TestLatestCompletedIDXWeekday(), latestCompletedIDXWeekday(), DataHealthResponse, ProviderSummary, stubSyncRepo, fakeSyncRepo, ProviderHealth, SyncLog

### Community 14 - "Community 14"
Cohesion: 0.18
Nodes (15): cleanup(), priceEl, Props, renderCharts(), rsiEl, { series, support20 = null, resistance20 = null, theme = 'dark' }, cleanup(), container (+7 more)

### Community 15 - "Community 15"
Cohesion: 0.22
Nodes (16): TestRunBacktestWalkForwardAndCSVExport(), TestSimulateTradeConservativeExecutionRules(), TestCalendarHolidaysAndSessions(), FromInt(), almostEqual(), TestHandCalculatedSMAAndWilderRSI(), TestPersistentDowntrendAndMissingLiquidity(), TestRejectsUnsortedBars() (+8 more)

### Community 16 - "Community 16"
Cohesion: 0.20
Nodes (11): NewResilientClient(), parseRetryAfter(), sleepWithContext(), TestResilientClientDoesNotRetry401(), TestResilientClientRedactsSecretsInErrors(), TestResilientClientRetries429And5xxOnly(), New(), TestYahooDailyBarsHandles404AsEmpty() (+3 more)

### Community 17 - "Community 17"
Cohesion: 0.12
Nodes (17): BacktestRun, adminToken, btName, endDate, err, loadDetail(), loading, loadRuns() (+9 more)

### Community 18 - "Community 18"
Cohesion: 0.30
Nodes (16): Compute(), ComputeSeries(), maxSlice(), mean(), medianFixed(), medianFloat(), minSlice(), ptr() (+8 more)

### Community 19 - "Community 19"
Cohesion: 0.12
Nodes (15): compilerOptions, allowImportingTsExtensions, isolatedModules, lib, module, moduleDetection, moduleResolution, noEmit (+7 more)

### Community 20 - "Community 20"
Cohesion: 0.23
Nodes (5): stubInstRepo, ListFilter, Record, Stats, fakeInstrumentRepo

### Community 21 - "Community 21"
Cohesion: 0.15
Nodes (10): activeTab, navItems, selectedSymbol, sysHealth, TabId, theme, toggleTheme(), applyTheme() (+2 more)

### Community 22 - "Community 22"
Cohesion: 0.13
Nodes (14): BacktestMetrics, ComponentScores, EvidenceItem, IndicatorSnapshot, InstrumentStats, OHLCVStats, ProviderSummary, RejectionReason (+6 more)

### Community 23 - "Community 23"
Cohesion: 0.18
Nodes (12): CandidateDetail, buildPlanMetrics(), detail, entryArea(), err, idxTick(), loading, Props (+4 more)

### Community 24 - "Community 24"
Cohesion: 0.14
Nodes (14): ScanResult, ScanRun, activeRun, err, includeRejected, loading, loadResults(), loadRuns() (+6 more)

### Community 25 - "Community 25"
Cohesion: 0.31
Nodes (11): NewService(), NewService(), DBPinger, Service, ServiceParams, Repository, Repository, Service (+3 more)

### Community 26 - "Community 26"
Cohesion: 0.36
Nodes (7): TestSettingsNeverLeaksSecretsAndAdminAuthEnforcesToken(), NewHandler(), TestDataHealthBlocksScanWhenUnverifiedOrEmpty(), TestSystemHealthOKAndDegraded(), NewService(), New(), New()

### Community 27 - "Community 27"
Cohesion: 0.48
Nodes (3): stubOHLCVRepo, SeriesStat, Stats

### Community 28 - "Community 28"
Cohesion: 0.47
Nodes (6): IDXTickSize(), IsValidIDXTick(), RoundDownToIDXTick(), RoundUpToIDXTick(), TestIDXTickSize(), TestRoundToIDXTick()

### Community 29 - "Community 29"
Cohesion: 0.40
Nodes (3): fixedPtr(), strPtr(), WriteTradesCSV()

## Knowledge Gaps
- **3 isolated node(s):** `github.com/wahyudi-komite/idx-swing/backend`, `MYSQL_PWD`, `MYSQL_PWD`
  These have ≤1 connection - possible missing edges. (Counts symbols only; 160 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Fixed` connect `Community 10` to `Community 0`, `Community 2`, `Community 5`, `Community 6`, `Community 8`, `Community 15`, `Community 18`, `Community 28`, `Community 29`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **What connects `github.com/wahyudi-komite/idx-swing/backend`, `MYSQL_PWD`, `MYSQL_PWD` to the rest of the system?**
  _3 weakly-connected nodes found - possible missing edges._
- **Should `Community 0` be split into smaller, more focused modules?**
  _Cohesion score 0.12759051186017478 - nodes in this community are weakly interconnected._
- **Why does `Server` connect `Community 1` to `Community 0`, `Community 3`, `Community 8`, `Community 9`, `Community 12`, `Community 25`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.08184143222506395 - nodes in this community are weakly interconnected._
- **Why does `Run()` connect `Community 12` to `Community 0`, `Community 1`, `Community 3`, `Community 5`, `Community 8`, `Community 15`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.07213114754098361 - nodes in this community are weakly interconnected._