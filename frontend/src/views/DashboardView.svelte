<script lang="ts">
  import { onMount } from 'svelte';
  import type { DashboardPayload } from '../lib/types';
  import { badgeClass, formatIDR, formatNumber, formatTimestamp } from '../lib/format';

  interface Props {
    onSelectSymbol: (symbol: string) => void;
    onNavigate: (tab: string) => void;
  }

  let { onSelectSymbol, onNavigate }: Props = $props();
  let data: DashboardPayload | null = $state(null);
  let loading = $state(true);
  let err = $state('');

  async function load() {
    loading = true;
    err = '';
    try {
      const res = await fetch('/api/v1/dashboard');
      const ct = res.headers.get('content-type') || '';
      if (ct.includes('application/json')) {
        data = await res.json();
      } else {
        throw new Error(`Dashboard returned HTTP ${res.status}`);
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
      <strong class="metric-val">{formatNumber(data.latest_scan?.qualified_count ?? 0)} / 4</strong>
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
        <p class="muted">No qualifying candidates yet. Run sync and daily scan once provider data is verified.</p>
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
          <table>
            <thead><tr><th>Rejection Code</th><th>Count</th></tr></thead>
            <tbody>
              {#each Object.entries(data.latest_scan.rejection_breakdown) as [code, cnt]}
                <tr><td><code>{code}</code></td><td>{formatNumber(cnt)}</td></tr>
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
    <p class="eyebrow">PROVIDER FRESHNESS</p>
    <h3>Market Data Providers</h3>
    <div class="table-wrap">
      <table>
        <thead><tr><th>Provider</th><th>Role</th><th>Configured</th><th>Contract</th><th>Health</th><th>Last Success</th></tr></thead>
        <tbody>
          {#each data.data_health.providers as p}
            <tr>
              <td><strong>{p.name}</strong></td>
              <td>{p.role}</td>
              <td><span class={badgeClass(p.configured ? 'ok' : 'warning')}>{p.configured ? 'yes' : 'no'}</span></td>
              <td><span class={badgeClass(p.contract_verified ? 'ok' : 'blocked')}>{p.contract_verified ? 'verified' : 'unverified'}</span></td>
              <td><span class={badgeClass(p.last_status)}>{p.last_status}</span></td>
              <td>{formatTimestamp(p.last_success_at)}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </section>
{/if}
