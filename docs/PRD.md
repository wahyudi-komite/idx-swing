# Product Requirements Document (PRD)
# IDX Penny Stock Swing Scanner

Status: Baseline implementation specification
Repository: https://github.com/wahyudi-komite/idx-swing
Market: Indonesia Stock Exchange (IDX / BEI)
Timezone: Asia/Jakarta

## 1. Product vision

Build a lightweight, self-hosted scanner that identifies IDX low-priced shares showing early accumulation and technically plausible short swing opportunities. The scanner should find candidates before an extended breakout, not chase stocks after a sharp spike.

This is a research and decision-support product. It does not place trades and must not promise returns.

### Primary objective

After each completed IDX trading session, rank up to four eligible stocks that:
- Have a latest valid close between Rp50 and Rp250 inclusive.
- Show evidence of early accumulation, improving price structure, or compression near a potential breakout.
- Have adequate liquidity and sufficient valid history.
- Pass all hard risk and data-quality filters.
- Score at least 75/100.

Research horizon: maximum 15 trading sessions. Baseline evaluation levels are TP1 +10%, TP2 +15%, and initial stop-loss -5%. These are test parameters, not expected or guaranteed returns.

## 2. Users and use cases

Primary user: an IDX market participant seeking a repeatable and explainable screening process.

Core use cases:
1. Review a ranked watchlist after market close.
2. Understand why a ticker passed or failed.
3. Inspect price, volume, moving averages, RSI, relative volume, and accumulation evidence.
4. Review historical signals and outcomes.
5. Evaluate the strategy using realistic backtests.
6. Receive Telegram notifications for qualifying candidates and data/system failures.
7. Monitor provider freshness, synchronization, and application health.

## 3. Scope

### In scope
- IDX instrument master synchronization.
- Daily OHLCV ingestion, validation, and historical storage.
- Primary and fallback market-data providers.
- Data quality and provider health monitoring.
- Configurable universe and hard filters.
- Technical feature calculation and explainable scoring.
- Daily ranked watchlist, maximum four candidates by default.
- Candidate details, signal lifecycle, and historical outcomes.
- Backtesting with fees, slippage, conservative execution, and walk-forward validation.
- Telegram Bot API notifications.
- Responsive web dashboard.
- Linux VPS deployment using Go binary, systemd, MySQL 8, and Nginx.

### Out of scope for initial release
- Automatic brokerage/order execution.
- Intraday tick-level scanning.
- Paid data plans unless separately approved.
- ML prediction models before a reliable baseline exists.
- Exchanges other than IDX.

## 4. Strategy baseline

All thresholds should be configurable. Persist the strategy configuration version used for each scan and backtest.

### 4.1 Universe
- Exchange: IDX.
- Instrument type: listed ordinary equities; explicitly classify other instrument types.
- Latest valid completed daily close: Rp50–Rp250 inclusive.
- Store the full instrument master. Apply the price range during scanning; never delete instruments merely because their price is outside the range.

### 4.2 Hard eligibility and risk filters

Reject a ticker from the daily candidate list if:
1. It is suspended, delisted, or has a special monitoring / special notation status excluded by the configured policy.
2. Required market data is stale, incomplete, malformed, or inconsistent.
3. It has fewer than 15 active trading sessions in the latest 20 expected trading sessions.
4. Median daily traded value across the latest 20 sessions is below Rp1,000,000,000.
5. It shows persistent downtrend / repeated lower lows under the documented trend rule.
6. Its latest valid close is outside Rp50–Rp250.
7. Required indicator inputs are unavailable.
8. Corporate-action adjustment inconsistencies make the series unsafe to compare.

Use provider-supplied traded value where available. Do not silently label close multiplied by volume as exact traded value. If reliable traded value is unavailable, mark liquidity unknown and apply the conservative default: do not qualify until reliable liquidity data exists.

Persist rejection reasons for audit and UI display.

### 4.3 Weighted score

Score eligible candidates from 0 to 100:

| Category | Weight | Evidence |
|---|---:|---|
| Trend / Higher Low | 25 | Higher-low structure, price vs MA20/MA50, MA alignment, no persistent lower lows |
| Accumulation / Volume | 25 | Relative volume, up-day volume expansion, pullback volume contraction, bullish volume dominance |
| Momentum | 15 | RSI regime and direction, improving momentum, avoid overextended moves |
| Early Breakout Potential | 20 | Range compression, proximity to resistance, tightening range, improving closes without chasing |
| Liquidity / Risk | 15 | Traded value, active trading frequency, volatility/gap risk, data reliability |

Rules:
- Score must be deterministic and explainable.
- Persist component scores and reason/evidence codes, not only total score.
- Hard-filter failures cannot receive a qualifying score.
- Minimum score: 75.
- Strong candidate threshold: 85.
- Maximum daily candidates: 4.
- Return fewer than four if fewer qualify. Never relax filters to fill the list.

### 4.4 Initial indicator parameters

These are starting research parameters and must be configurable and validated by backtesting:
- Moving averages: MA5, MA20, MA50.
- RSI preferred baseline zone: 45–60. RSI above 70 is not automatically a buy signal.
- Relative volume: latest volume versus a documented rolling baseline; 1.5x is the initial strong-volume reference.
- Trend: higher-low structure and price/MA relationships.
- Accumulation: compare up-day and down-day volume, accounting for price change and one-off abnormal volume.
- Compression: narrowing true range / rolling range near a defined resistance area.
- Momentum: rate of change and close progression without rewarding late vertical moves.

Document every formula, lookback, warm-up period, null policy, and test fixture. A scan for session T may use only information available at the close of T.

## 5. Signal lifecycle and trade evaluation

Distinguish candidate, entry pending, active evaluation, TP1 reached, TP2 reached, stop-loss reached, expired, and invalidated.

### 5.1 Backtest rules
- Generate signal only after the completed session close.
- Earliest assumed entry is the next trading session, never the same close used to generate the signal.
- Entry convention must be explicit and configurable. Baseline: next session open with conservative slippage.
- Initial stop-loss: -5%.
- TP1: +10%.
- TP2: +15%.
- Maximum holding period: 15 trading sessions.
- Include configurable buy/sell fees, taxes/levies where applicable, and slippage.
- If a daily candle touches both stop-loss and a target, assume stop-loss occurs first unless intraday data proves otherwise.
- Handle opening gaps conservatively; never assume a fill better than a realistically executable price.
- Handle suspensions, missing bars, delistings, corporate actions, and price limits explicitly. Never fabricate fills.

### 5.2 Performance metrics
Report:
- Signal count and completed trade count.
- Win rate.
- TP1 hit rate, TP2 hit rate, stop-loss rate, expiry/time-exit rate.
- Average and median net return.
- Profit factor and expectancy per trade.
- Maximum drawdown of portfolio/equity curve.
- MAE and MFE.
- Average and median holding sessions.
- Results by year, market regime, score band, and ticker where sample size permits.

### 5.3 Backtest integrity
- Target 2–3 years of daily history when provider terms and coverage permit. Document actual coverage.
- If free data provides only one year, disclose that limitation; do not imply a 2–3 year test.
- Use chronological train/validation/test splits or walk-forward validation.
- Prevent look-ahead bias in features, universe membership, corporate-action adjustments, and entry/exit logic.
- Include delisted/suspended securities when historical data is available to reduce survivorship bias.
- Record source, data version, strategy configuration, cost assumptions, and run timestamp.
- Do not tune parameters against the final holdout period.

## 6. Market data requirements

### 6.1 Providers
- Primary: DataCedar.
- Fallback: API.co.id.
- Verify endpoints, authentication, pagination, quotas, symbol mapping, and JSON schemas against real authenticated responses before production use.
- Never invent response fields or assume sample schemas are authoritative.
- Hide provider-specific logic behind a normalized Go interface.
- Fallback must not silently mix adjusted and unadjusted prices or incompatible symbol mappings.
- Never log API keys or sensitive headers.

### 6.2 Required data entities
Instrument master:
- Ticker, company name, exchange, asset class, listing/status metadata, provider mapping, active flag, sync timestamp.

Daily OHLCV:
- Instrument, trading date, open, high, low, close, volume, optional provider-supplied traded value, provider, adjustment type, source timestamp.

Sync run:
- Provider, sync type, start/end time, status, records read/inserted/updated, error, metadata.

Provider health:
- Last success/failure, status, consecutive failures, last error.

### 6.3 Data integrity
- Keep raw and adjusted price series separate.
- Unique bar identity includes instrument, trading date, provider, and adjustment type.
- Validate OHLC invariants: high >= open/close/low; low <= open/close/high; positive prices; valid volume.
- Model legitimate zero-volume/no-trade sessions explicitly if supplied; do not treat them as ordinary traded candles.
- Use idempotent upserts and resumable sync ranges.
- Respect provider rate limits; handle HTTP 429 and Retry-After.
- Retry transient errors only, using bounded exponential backoff.
- Compare missing bars with the IDX trading calendar; weekends and exchange holidays are not missing sessions.
- Block signals from stale or partial data.

## 7. Functional requirements

### FR-01 Instrument master
Synchronize IDX instruments, normalize tickers/provider IDs, track listing/suspension/special status where supplied, preserve source and sync timestamp, and never delete historical instruments.

### FR-02 Daily market data
Fetch historical and incremental bars, support date ranges and provider quotas, validate and persist idempotently, record sync statistics/failures, and safely rerun failed ranges.

### FR-03 Data quality and health
Health endpoint reports application and database availability. Dashboard shows latest successful instrument and OHLCV sync, stale data, missing sessions, provider failures, and incomplete coverage. Block scans when minimum data-quality requirements fail.

### FR-04 Scanner engine
Run after IDX session completion and data availability. Apply hard filters before scoring. Calculate documented indicators and weighted score. Return at most four candidates scoring >=75. Explain score contributions and rejection reasons. Save scan run, configuration version, input data timestamp, and results.

### FR-05 Candidate dashboard
Show scan date, symbol, company name, close, score, score band, and key reasons. Detail view shows price/volume chart, MA5/20/50, RSI, relative volume, signal lifecycle, data freshness, and source.

### FR-06 Backtesting
Use the same strategy logic as the live scanner where applicable. Enforce next-session entry, conservative gap and same-candle execution, fees and slippage. Provide all metrics in Section 5 and CSV export.

### FR-07 Telegram notifications
Send a daily summary only after a successful scan; candidate details only for qualifying scores; operational alerts for repeated provider failures/stale data. Deduplicate by scan run and candidate. Keep bot token/chat ID server-side. Notification failures must not fail sync or scanning.

### FR-08 Configuration
Make thresholds, schedules, provider selection, and notification settings configurable. Version strategy configurations used by historical scans. Never commit secrets.

## 8. User interface

Responsive desktop-first UI with usable mobile layout.

Main navigation:
1. Dashboard
2. Daily Scanner
3. Watchlist / Candidate Detail
4. Backtest
5. Data Health
6. Settings

Dashboard: latest scan status/time, eligible universe count, hard-filter rejection breakdown, candidate count/score distribution, provider status/freshness, latest sync.

Daily Scanner: ranked list (maximum four by default), score breakdown, positive evidence, risk warnings, price/liquidity, scan date and score filters.

Candidate detail: daily candlestick chart, volume bars, MA5/20/50, RSI, relative volume, compression/support/resistance context with calculation explanation, historical outcomes.

Data Health: provider status, quota/rate-limit information where available, last successful sync, latest stored trading date, missing/incomplete counts, recent logs/errors.

Use Lightweight Charts. All chart values must come from persisted and validated data.

## 9. Approved technical architecture

Do not replace the chosen stack without explicit approval.

Backend:
- Go single compiled binary.
- Chi HTTP router.
- MySQL 8.
- database/sql with MySQL driver or a justified lightweight repository layer.
- CLI modes: serve, sync, and maintenance commands as required.
- Separate systemd API and scheduled sync services.

Frontend:
- Svelte 5, Vite, TypeScript.
- Lightweight Charts.
- Static build served by Nginx.
- Node.js is development/CI build dependency only. No Node runtime or node_modules on production VPS.

Hosting:
- Linux VPS.
- Nginx serves frontend and reverse proxies /api to Go on loopback.
- systemd manages API and scheduled worker.
- MySQL database/schema: idx_scanner.
- Timezone Asia/Jakarta.
- Telegram Bot API.
- No Docker requirement for this application.

Keep dependencies small for a constrained VPS. Use context cancellation, request timeouts, bounded DB pools, structured logs, parameterized SQL, non-root production user, and external secret configuration.

## 10. Non-functional requirements

Performance:
- Dashboard APIs should respond quickly under normal use.
- Long sync/backtest jobs run in background, not inside HTTP requests.
- Process OHLCV in batches; avoid loading full history into memory.
- Limit provider concurrency according to quotas and VPS resources.

Reliability:
- Failed syncs are resumable.
- Provider failure cannot corrupt existing good data.
- Fallback is used only when configured and compatible.
- Health distinguishes API availability from DB availability.
- Persist job status and error details.

Security:
- Never expose provider keys or Telegram secrets to browser code.
- Use least-privilege database credentials.
- Validate input and parameterize SQL.
- Restrict administrative endpoints and use HTTPS in production.
- Do not store brokerage credentials.

Maintainability:
- Unit tests for indicators, filters, scoring, provider parsing, and trade simulation.
- Fixture tests for provider payloads.
- Integration tests for MySQL persistence/idempotency.
- Document configuration and deployment.

## 11. Deployment

Baseline paths:
- Binary: /opt/idx-swing/bin/idx-scanner
- Environment: /etc/idx-swing/idx-swing.env
- Static frontend: /var/www/idx-swing
- Nginx site: /etc/nginx/sites-available/idx-swing
- systemd: idx-swing.service, idx-swing-sync.service, idx-swing-sync.timer

Workflow:
1. CI runs Go tests and frontend checks/build.
2. CI creates Linux binary and static frontend artifact.
3. Deploy binary and frontend dist to VPS.
4. Apply backward-compatible migrations.
5. Restart API service.
6. Verify health endpoint and frontend.
7. Run controlled manual sync and inspect logs before enabling scheduled sync.

Never run destructive migrations automatically. Back up database before schema changes. Do not modify or remove unrelated applications/services on the VPS.

## 12. Milestones and definition of done

### Phase 1 — Data Foundation
- Go API compiles and starts.
- MySQL connection and migrations work on a clean database.
- Health endpoint accurately reports API and DB status.
- DataCedar authenticated response schema verified.
- DataCedar instrument and daily-bar adapters implemented and fixture-tested.
- API.co.id response schema verified and fallback implemented, or documented as blocked with evidence.
- Instrument sync is idempotent.
- Daily OHLCV sync is idempotent and resumable.
- Data validation, provider health, and sync logs work.
- Svelte frontend builds and displays real system/data health.
- Deployment artifacts and runbook tested.

### Phase 2 — Scanner Engine
- IDX trading-session calendar support.
- MA, RSI, relative volume, trend, accumulation, momentum, and compression calculations.
- Hard filters and explicit rejection reasons.
- Weighted score and versioned configuration.
- Daily scan persistence and reproducible results.
- Unit tests with hand-calculated indicator fixtures.

### Phase 3 — Dashboard and Notifications
- Dashboard and candidate list use real API data.
- Candidate detail chart using Lightweight Charts.
- Data Health page.
- Telegram summary and operational alerts.
- Duplicate notification prevention.

### Phase 4 — Backtesting and Validation
- Next-session entry simulation.
- Conservative gap and same-candle handling.
- Costs and slippage.
- TP/SL/expiry lifecycle.
- Metrics and CSV export.
- Walk-forward validation and out-of-sample reporting.
- Disclose data coverage and limitations.

### Phase 5 — Production hardening
- Security review and least-privilege service setup.
- Automated CI tests/build.
- Deployment and rollback runbook.
- Backup/restore procedure.
- Monitoring and alert verification.
- Production smoke test.

A phase is complete only when acceptance criteria pass and documentation is updated. Placeholder functions do not count as completed features.

## 13. Complete product acceptance criteria

Ready for initial production use only when:
1. Data comes from verified provider responses and has traceable provenance.
2. Latest expected trading session is complete or explicitly unavailable.
3. Filters and scoring produce explainable, reproducible results.
4. Dashboard displays the same persisted results as the backend.
5. Backtests avoid look-ahead and survivorship errors to the extent supported by data, and disclose limitations.
6. Costs, slippage, gap risk, and conservative candle ordering are included.
7. Telegram notifications are deduplicated and secrets remain private.
8. Deployment, rollback, backup, and health checks are tested.
9. Automated tests pass in CI.
10. No profitability claim is made without robust out-of-sample evidence.

## 14. Instructions for Antigravity / AI coding agent

You are the implementation agent for this repository. Deliver the complete product described here, not merely a plan or scaffold.

Mandatory rules:
1. Read this PRD, README.md, docs/ARCHITECTURE.md, and docs/PHASE1_ACCEPTANCE.md before changing code.
2. Audit the existing repository and preserve working code. Never overwrite files blindly.
3. Work milestone by milestone in order.
4. Before implementing an external provider adapter, inspect official documentation and verify a real authenticated response. Never fabricate endpoints, payload fields, or credentials.
5. If API keys, account permissions, VPS credentials, Telegram token, or user decisions are missing, complete safe independent work, document the exact blocker, and ask for the missing input. Never invent secrets.
6. Write tests alongside implementation. Run tests, static checks, and production builds after meaningful changes. Fix failures before advancing.
7. Keep the approved stack and deployment model. Do not introduce NestJS, Angular, Docker, Redis, or heavyweight frameworks without explicit approval.
8. Do not deploy to or modify the user's VPS unless explicitly instructed and target/credentials are provided. Do not disrupt existing applications.
9. Never commit .env files, API keys, Telegram tokens, private data, or generated market data.
10. Update README, architecture docs, acceptance checklist, and runbook as implementation evolves.
11. Maintain docs/IMPLEMENTATION_STATUS.md with completed work, exact test commands/results, limitations, and next task.
12. Commit in small, descriptive changes. A task is not complete until its acceptance criteria and tests pass.
13. Use decimal-safe arithmetic where appropriate for financial calculations; document rounding and IDX tick-size handling.
14. Treat output as screening research, not investment advice or a promise of performance.

Required first actions:
- Audit repository and identify placeholders/incomplete code.
- Create/update docs/IMPLEMENTATION_STATUS.md.
- Run Go formatting, Go tests/build, frontend install/check/build; report actual baseline results.
- Fix scaffold defects before feature development.
- Complete Phase 1 end-to-end: verified DataCedar integration, instrument sync, daily OHLCV ingestion, MySQL persistence, data-quality checks, health dashboard, and deployment artifacts.
- Provide exact local setup and verification commands.
- Continue through all phases until complete or an external blocker is documented with evidence. Do not stop after producing another checklist.

For each milestone, report implemented files/features, exact commands and actual test results, provider verification evidence without secrets, passed/failed acceptance criteria, blockers, and the next concrete action.
