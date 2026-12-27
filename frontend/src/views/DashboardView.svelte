<script lang="ts">
  import { onMount } from 'svelte';
  import type { DashboardPayload, SignalRecord } from '../lib/types';
  import { badgeClass, formatIDR, formatNumber, formatPct, formatTimestamp } from '../lib/format';

  interface Props {
    onSelectSymbol: (symbol: string) => void;
    onNavigate: (tab: string) => void;
  }

  let { onSelectSymbol, onNavigate }: Props = $props();
  let data: DashboardPayload | null = $state(null);
  let signals: SignalRecord[] = $state([]);
  let signalFilter: 'all' | 'open' | 'closed' = $state('all');
  let loading = $state(true);
  let err = $state('');

  const filteredSignals = $derived(
    signals.filter((s) => {
      const isOpen = s.status === 'entry_pending' || s.status === 'active_evaluation';
      if (signalFilter === 'open') return isOpen;
      if (signalFilter === 'closed') return !isOpen;
      return true;
    })
  );

  function signalLabel(status: string): string {
    switch (status) {
      case 'entry_pending':
        return 'Pending Entry';
      case 'active_evaluation':
        return 'Active';
      case 'tp1_reached':
        return 'TP1 Hit';
      case 'tp2_reached':
        return 'TP2 Hit';
      case 'stop_loss_reached':
        return 'SL Hit';
      case 'expired':
        return 'Expired';
      default:
        return status.replaceAll('_', ' ');
    }
  }

  async function load() {
    loading = true;
    err = '';
    try {
      const [dashRes, sigRes] = await Promise.all([
        fetch('/api/v1/dashboard'),
        fetch('/api/v1/signals?limit=50')
      ]);
      const ct = dashRes.headers.get('content-type') || '';
      if (ct.includes('application/json')) {
        data = await dashRes.json();
      } else {
        throw new Error(`Dashboard returned HTTP ${dashRes.status}`);
      }
      if (sigRes.ok && (sigRes.headers.get('content-type') || '').includes('application/json')) {
        const sj = await sigRes.json();
        signals = sj.items || [];
      }
    } catch (e) {
      err = e instanceof Error ? e.message : 'Unable to reach dashboard API';
    } finally {
      loading = false;
    }
  }

  onMount(load);
</script>

<div class="view-head">
  <div>
    <p class="eyebrow">OVERVIEW</p>
    <h2>Market &amp; Scanner Dashboard</h2>
  </div>
  <button type="button" class="btn" onclick={load} disabled={loading}>{loading ? 'Loading…' : 'Refresh'}</button>
</div>

{#if err}
  <section class="panel alert-err"><p>{err}</p></section>
{/if}

{#if data}
  {#if !data.data_health.scan_ready}
    <section class="panel alert-warn">
      <p class="eyebrow">DATA QUALITY GATE ACTIVE</p>
      <h3>Daily scanning is blocked until data foundation requirements pass</h3>
      <ul class="reasons">
        {#each data.data_health.blocking_reasons as reason}
          <li>{reason}</li>
        {/each}
      </ul>
      <button type="button" class="btn-secondary" onclick={() => onNavigate('data-health')}>Inspect Data Health</button>
    </section>
  {/if}

  <section class="grid-4">
    <article class="panel stat-card">
      <span class="label">Latest Scan</span>
      <strong class="metric-val">{data.latest_scan?.scan_date ?? 'None'}</strong>
      <span class={badgeClass(data.latest_scan?.status ?? 'unknown')}>{data.latest_scan?.status ?? 'no scan yet'}</span>
    </article>
    <article class="panel stat-card">
      <span class="label">Eligible Universe</span>
      <strong class="metric-val">{formatNumber(data.latest_scan?.eligible_count ?? 0)}</strong>
      <span class="sub">of {formatNumber(data.latest_scan?.universe_count ?? data.data_health.instruments.total)} tickers</span>
    </article>
    <article class="panel stat-card">
      <span class="label">Qualified Candidates</span>
      <strong class="metric-val">{formatNumber(data.latest_scan?.qualified_count ?? 0)} / 15</strong>
      <span class="sub">Min score 75 · Strong ≥ 85</span>
    </article>
    <article class="panel stat-card">
      <span class="label">Latest Stored OHLCV</span>
      <strong class="metric-val">{data.data_health.ohlcv.latest_trading_date ?? '-'}</strong>
      <span class={badgeClass(data.data_health.data_stale ? 'warning' : 'ok')}>
        {data.data_health.data_stale ? 'stale' : 'fresh'}
      </span>
    </article>
  </section>

  <section class="grid-2">
    <article class="panel">
      <div class="section-head">
        <div>
          <p class="eyebrow">TODAY'S RANKED LIST</p>
          <h3>Top Qualifying Candidates</h3>
        </div>
        <button type="button" class="link-btn" onclick={() => onNavigate('scanner')}>Open Daily Scanner</button>
      </div>
      {#if data.top_candidates.length === 0}
        <p class="muted">
          {#if data.latest_scan}
            No new candidates met all hard filters and score &ge; 75 on {data.latest_scan.scan_date}. Previously triggered signals remain tracked below.
          {:else}
            No qualifying candidates yet. Run sync and daily scan once provider data is verified.
          {/if}
        </p>
      {:else}
        <div class="cand-list">
          {#each data.top_candidates as c}
            <button type="button" class="cand-row" onclick={() => onSelectSymbol(c.symbol)}>
              <div>
                <strong>#{c.rank_position} {c.symbol}</strong>
                <span class="sub"> · {c.company_name}</span>
                <div class="sub">Close {formatIDR(c.close_price)} · Med Val {formatIDR(c.median_value_traded)}</div>
              </div>
              <div class="right">
                <span class="score-pill">{c.total_score.toFixed(1)}</span>
                <span class={badgeClass(c.score_band)}>{c.score_band}</span>
              </div>
            </button>
          {/each}
        </div>
      {/if}
    </article>

    <article class="panel">
      <p class="eyebrow">HARD FILTER AUDIT</p>
      <h3>Rejection Breakdown &amp; Score Distribution</h3>
      <div class="dist-row">
        <span>Strong (≥85): <strong>{data.score_distribution.strong ?? 0}</strong></span>
        <span>Qualifying (75–84): <strong>{data.score_distribution.qualifying ?? 0}</strong></span>
        <span>Watchlist (&lt;75): <strong>{data.score_distribution.watchlist ?? 0}</strong></span>
        <span>Rejected: <strong>{data.score_distribution.rejected ?? 0}</strong></span>
      </div>
      {#if data.latest_scan && Object.keys(data.latest_scan.rejection_breakdown || {}).length > 0}
        <div class="table-wrap">
          <table class="m-cards">
            <thead><tr><th>Rejection Code</th><th>Count</th></tr></thead>
            <tbody>
              {#each Object.entries(data.latest_scan.rejection_breakdown) as [code, cnt]}
                <tr><td data-label="Code"><code>{code}</code></td><td data-label="Count">{formatNumber(cnt)}</td></tr>
              {/each}
            </tbody>
          </table>
        </div>
      {:else}
        <p class="muted">Hard-filter rejection counts will appear after the first daily scan.</p>
      {/if}
    </article>
  </section>

  <section class="panel">
    <div class="section-head">
      <div>
        <p class="eyebrow">PERSISTENT SIGNAL TRACKER</p>
        <h3>All Recorded Signals (Active, SL, TP &amp; Expired)</h3>
      </div>
      <div class="controls" role="group" aria-label="Filter recorded signals">
        <button
          type="button"
          class={signalFilter === 'all' ? 'btn' : 'btn-secondary'}
          aria-pressed={signalFilter === 'all'}
          onclick={() => (signalFilter = 'all')}
        >
          All ({signals.length})
        </button>
        <button
          type="button"
          class={signalFilter === 'open' ? 'btn' : 'btn-secondary'}
          aria-pressed={signalFilter === 'open'}
          onclick={() => (signalFilter = 'open')}
        >
          Open ({signals.filter((s) => s.status === 'entry_pending' || s.status === 'active_evaluation').length})
        </button>
        <button
          type="button"
          class={signalFilter === 'closed' ? 'btn' : 'btn-secondary'}
          aria-pressed={signalFilter === 'closed'}
          onclick={() => (signalFilter = 'closed')}
        >
          Closed ({signals.filter((s) => s.status !== 'entry_pending' && s.status !== 'active_evaluation').length})
        </button>
      </div>
    </div>

    <div class="table-wrap" style="margin-top: 10px;">
      <table class="m-cards">
        <thead>
          <tr>
            <th>Symbol</th>
            <th>Signal Date</th>
            <th>Status</th>
            <th>Entry</th>
            <th>SL / TP1 / TP2</th>
            <th>Hold</th>
            <th>MAE / MFE</th>
            <th>Exit / Return</th>
          </tr>
        </thead>
        <tbody>
          {#if filteredSignals.length === 0}
            <tr>
              <td colspan="8" class="muted">
                {signals.length === 0
                  ? 'No signals have been triggered yet.'
                  : 'No signals match the selected filter.'}
              </td>
            </tr>
          {:else}
            {#each filteredSignals as s}
              <tr>
                <td data-label="Symbol">
                  <div>
                    <button type="button" class="link-btn" onclick={() => onSelectSymbol(s.symbol)}>
                      {s.symbol}
                    </button>
                    <div class="sub">Score {s.total_score.toFixed(1)}</div>
                  </div>
                </td>
                <td data-label="Signal Date">{s.signal_date}</td>
                <td data-label="Status"><span class={badgeClass(s.status)}>{signalLabel(s.status)}</span></td>
                <td data-label="Entry">
                  {#if s.entry_price}
                    <div>
                      <strong>{formatIDR(s.entry_price)}</strong>
                      <div class="sub">{s.entry_date}</div>
                    </div>
                  {:else}
                    <div>
                      <span class="muted">Pending</span>
                      <div class="sub">Ref {formatIDR(s.signal_close)}</div>
                    </div>
                  {/if}
                </td>
                <td data-label="SL / TP1 / TP2">{formatIDR(s.stop_loss_price)} / {formatIDR(s.tp1_price)} / {formatIDR(s.tp2_price)}</td>
                <td data-label="Hold">{s.holding_sessions} / {s.max_hold_sessions}d</td>
                <td data-label="MAE / MFE">{formatPct(s.mae_pct, true)} / {formatPct(s.mfe_pct, true)}</td>
                <td data-label="Exit / Return">
                  {#if s.exit_price}
                    <div>
                      <strong>{formatIDR(s.exit_price)}</strong>
                      <div class="sub">{s.exit_date} · {formatPct(s.net_return_pct, true)}</div>
                    </div>
                  {:else if s.last_price}
                    <div>
                      <strong>Last {formatIDR(s.last_price)}</strong>
                      <div class="sub">
                        {s.last_price_date ?? 'Open'}{s.unrealized_return_pct !== undefined && s.unrealized_return_pct !== null ? ` · ${formatPct(s.unrealized_return_pct, true)}` : ''}
                      </div>
                    </div>
                  {:else}
                    <span class="muted">Open</span>
                  {/if}
                </td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
  </section>

  <section class="panel">
    <p class="eyebrow">PROVIDER FRESHNESS</p>
    <h3>Market Data Providers</h3>
    <div class="table-wrap">
      <table class="m-cards">
        <thead><tr><th>Provider</th><th>Role</th><th>Configured</th><th>Contract</th><th>Health</th><th>Last Success</th></tr></thead>
        <tbody>
          {#each data.data_health.providers as p}
            <tr>
              <td data-label="Provider"><strong>{p.name}</strong></td>
              <td data-label="Role">{p.role}</td>
              <td data-label="Configured"><span class={badgeClass(p.configured ? 'ok' : 'warning')}>{p.configured ? 'yes' : 'no'}</span></td>
              <td data-label="Contract"><span class={badgeClass(p.contract_verified ? 'ok' : 'blocked')}>{p.contract_verified ? 'verified' : 'unverified'}</span></td>
              <td data-label="Health"><span class={badgeClass(p.last_status)}>{p.last_status}</span></td>
              <td data-label="Last Success">{formatTimestamp(p.last_success_at)}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </section>
{/if}
