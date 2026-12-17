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
