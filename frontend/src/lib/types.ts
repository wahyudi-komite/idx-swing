export interface SystemHealth {
  status: string;
  api: string;
  database: string;
  timezone: string;
  server_time: string;
  version: string;
  primary_provider: string;
  fallback_provider: string;
}

export interface InstrumentStats {
  total: number;
  active: number;
  inactive: number;
  last_synced_at: string | null;
}

export interface SeriesStat {
  provider: string;
  adjustment_type: string;
  bar_count: number;
  instrument_count: number;
  latest_date: string | null;
}

export interface OHLCVStats {
  total_bars: number;
  instruments_with_bars: number;
  latest_trading_date: string | null;
  series: SeriesStat[];
}

export interface ProviderSummary {
  name: string;
  role: string;
  base_url: string;
  configured: boolean;
  contract_verified: boolean;
  last_status: string;
  consecutive_failures: number;
  last_success_at: string | null;
  last_failure_at: string | null;
  last_error?: string;
  notes: string;
}

export interface SyncLog {
  id: number;
  provider: string;
  sync_type: string;
  started_at: string;
  finished_at: string | null;
  status: string;
  records_read: number;
  records_inserted: number;
  records_updated: number;
  error_message?: string;
}

export interface DataHealth {
  status: string;
  database: string;
  server_time: string;
  timezone: string;
  expected_trading_date: string;
  data_stale: boolean;
  scan_ready: boolean;
  blocking_reasons: string[];
  instruments: InstrumentStats;
  ohlcv: OHLCVStats;
  providers: ProviderSummary[];
  recent_syncs: SyncLog[];
}

export interface RejectionReason {
  code: string;
  message: string;
}

export interface ComponentScores {
  trend: number;
  accumulation: number;
  momentum: number;
  breakout: number;
  liquidity: number;
}

export interface EvidenceItem {
  category: string;
  code: string;
  points: number;
  detail: string;
}

export interface IndicatorSnapshot {
  as_of_date: string;
  total_bars: number;
  traded_bars: number;
  close: number;
  ma5: number | null;
  ma20: number | null;
  ma50: number | null;
  rsi14: number | null;
  rsi_slope3: number | null;
  volume_latest: number;
  relative_volume: number | null;
  bullish_volume_share20: number | null;
  pullback_volume_ratio10: number | null;
  roc5: number | null;
  atr_pct: number | null;
  compression_ratio: number | null;
  resistance20: number | null;
  support20: number | null;
  proximity_to_resistance: number | null;
  avg_gap_pct20: number | null;
  higher_low_detected: boolean;
  persistent_downtrend: boolean;
  median_value_traded20: string | null;
}

export interface ScanResult {
  id: number;
  scan_run_id: number;
  instrument_id: number;
  symbol: string;
  company_name: string;
  trading_date: string;
  close_price: string;
  median_value_traded: string | null;
  active_sessions_20d: number;
  hard_filter_passed: boolean;
  rejection_reasons: RejectionReason[];
  total_score: number;
  score_band: string;
  rank_position: number | null;
  qualified: boolean;
  component_scores: ComponentScores;
  indicators?: IndicatorSnapshot;
  evidence: EvidenceItem[];
  risk_warnings: string[];
}

export interface ScanRun {
  id: number;
  scan_date: string;
  strategy_config_id: number;
  strategy_version?: string;
  provider: string;
  adjustment_type: string;
  input_data_latest_date: string | null;
  status: string;
  universe_count: number;
  eligible_count: number;
  qualified_count: number;
  rejection_breakdown: Record<string, number>;
  started_at: string;
  finished_at: string | null;
  error_message?: string;
}

export interface SignalRecord {
  id: number;
  symbol: string;
  signal_date: string;
  signal_close: string;
  total_score: number;
  score_band: string;
  status: string;
  entry_date: string | null;
  entry_price: string | null;
  stop_loss_price: string | null;
  tp1_price: string | null;
  tp2_price: string | null;
  max_hold_sessions: number;
  exit_date: string | null;
  exit_price: string | null;
  holding_sessions: number;
  net_return_pct: number | null;
  mae_pct: number | null;
  mfe_pct: number | null;
  last_price?: string | null;
  last_price_date?: string | null;
  unrealized_return_pct?: number | null;
}

export interface DashboardPayload {
  data_health: DataHealth;
  latest_scan: ScanRun | null;
  top_candidates: ScanResult[];
  score_distribution: Record<string, number>;
  recent_signals: SignalRecord[];
}

export interface ChartPoint {
  date: string;
  open: number;
  high: number;
  low: number;
  close: number;
  volume: number;
  ma5?: number | null;
  ma20?: number | null;
  ma50?: number | null;
  rsi14?: number | null;
}

export interface CandidateDetail {
  instrument: {
    id: number;
    symbol: string;
    company_name: string;
    exchange_code: string;
    asset_class: string;
    listing_status: string;
    special_notation: string;
    is_active: boolean;
    source_provider: string;
    last_synced_at: string | null;
  };
  provider: string;
  adjustment_type: string;
  chart_series: ChartPoint[];
  indicators: IndicatorSnapshot | null;
  latest_result: ScanResult | null;
  signal_history: SignalRecord[];
  explanation_note: string;
}

export interface SliceMetrics {
  trade_count: number;
  win_rate_pct: number;
  avg_net_return_pct: number;
  profit_factor: number;
}

export interface BacktestMetrics {
  signal_count: number;
  completed_trades: number;
  invalidated_signals: number;
  win_rate_pct: number;
  tp1_hit_rate_pct: number;
  tp2_hit_rate_pct: number;
  stop_loss_rate_pct: number;
  expiry_rate_pct: number;
  avg_net_return_pct: number;
  median_net_return_pct: number;
  profit_factor: number;
  expectancy_pct: number;
  max_drawdown_pct: number;
  total_portfolio_return_pct: number;
  avg_mae_pct: number;
  median_mae_pct: number;
  avg_mfe_pct: number;
  median_mfe_pct: number;
  avg_holding_sessions: number;
  median_holding_sessions: number;
  by_year: Record<string, SliceMetrics>;
  by_regime: Record<string, SliceMetrics>;
  by_score_band: Record<string, SliceMetrics>;
  by_ticker: Record<string, SliceMetrics>;
}

export interface EquityPoint {
  date: string;
  equity: number;
  drawdown_pct: number;
}

export interface WalkForwardFold {
  name: string;
  train_start: string;
  train_end: string;
  validation_start: string;
  validation_end: string;
  test_start: string;
  test_end: string;
  out_of_sample_metrics: BacktestMetrics;
}

export interface SimulatedTrade {
  symbol: string;
  signal_date: string;
  entry_date: string | null;
  exit_date: string | null;
  entry_price: string | null;
  exit_price: string | null;
  status: string;
  exit_reason: string;
  holding_sessions: number;
  gross_return_pct: number;
  net_return_pct: number;
  costs_pct: number;
  mae_pct: number;
  mfe_pct: number;
  score: number;
  score_band: string;
  market_regime: string;
}

export interface BacktestRun {
  id: number;
  name: string;
  start_date: string;
  end_date: string;
  provider: string;
  adjustment_type: string;
  strategy_version?: string;
  status: string;
  summary?: BacktestMetrics;
  walk_forward?: {
    method: string;
    folds: WalkForwardFold[];
    note: string;
  };
  equity_curve?: EquityPoint[];
  coverage_disclosure?: {
    start_date: string;
    end_date: string;
    calendar_days: number;
    trading_sessions: number;
    tickers_evaluated: number;
    inactive_tickers_included: number;
    limited_history_warning?: string;
    survivorship_note: string;
    execution_assumptions: string;
  };
  trades?: SimulatedTrade[];
  started_at: string;
  finished_at: string | null;
  error_message?: string;
}

export interface SettingsPayload {
  strategy_config_id: number;
  strategy: Record<string, unknown>;
  costs_baseline: Record<string, unknown>;
  timezone: string;
  primary_provider: string;
  fallback_provider: string;
  datacedar_key_set: boolean;
  apicoid_key_set: boolean;
  telegram_enabled: boolean;
  admin_auth_enabled: boolean;
  sync_schedule: string;
  recent_notifications: Array<{
    id: number;
    notification_type: string;
    dedup_key: string;
    status: string;
    sent_at: string | null;
    error_message?: string;
  }>;
}
