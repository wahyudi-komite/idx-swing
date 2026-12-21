<script lang="ts">
  import { onMount } from 'svelte';
  import type { DataHealth, SystemHealth } from '../lib/types';
  import { badgeClass, formatNumber, formatTimestamp } from '../lib/format';

  let health: SystemHealth | null = $state(null);
  let dataHealth: DataHealth | null = $state(null);
  let loading = $state(true);
  let apiError = $state('');

  async function refresh() {
    loading = true;
    apiError = '';
    try {
      const [hRes, dhRes] = await Promise.all([fetch('/api/health'), fetch('/api/v1/data-health')]);
      if ((hRes.headers.get('content-type') || '').includes('application/json')) {
        health = await hRes.json();
      }
      if ((dhRes.headers.get('content-type') || '').includes('application/json')) {
        dataHealth = await dhRes.json();
      }
    } catch (e) {
      apiError = e instanceof Error ? e.message : 'Unable to reach API';
    } finally {
      loading = false;
    }
  }

  onMount(refresh);
</script>

<div class="view-head">
  <div>
    <p class="eyebrow">DATA FOUNDATION &amp; INTEGRITY</p>
    <h2>Data Health, Providers &amp; Sync Audit</h2>
  </div>
  <button type="button" class="btn" onclick={refresh} disabled={loading}>{loading ? 'Refreshing…' : 'Refresh'}</button>
</div>

{#if apiError}
  <section class="panel alert-err"><p>{apiError}</p></section>
{/if}

<section class="panel status-strip">
  <div class="status-item">
    <span class="label">API Service</span>
    <span class={badgeClass(health?.api)}>{health?.api ?? 'offline'}</span>
  </div>
  <div class="status-item">
    <span class="label">MySQL 8</span>
    <span class={badgeClass(health?.database)}>{health?.database ?? 'unknown'}</span>
  </div>
  <div class="status-item">
    <span class="label">Scanner Gate</span>
    <span class={badgeClass(dataHealth?.scan_ready ? 'ready' : 'blocked')}>
      {dataHealth?.scan_ready ? 'scan ready' : 'blocked'}
    </span>
  </div>
  <div class="status-item">
    <span class="label">Expected Session</span>
    <strong>{dataHealth?.expected_trading_date ?? '-'}</strong>
  </div>
  <div class="status-item">
    <span class="label">Timezone</span>
    <strong>{health?.timezone ?? 'Asia/Jakarta'}</strong>
  </div>
</section>

{#if dataHealth && !dataHealth.scan_ready && dataHealth.blocking_reasons.length > 0}
  <section class="panel alert-warn">
    <p class="eyebrow">SIGNALS BLOCKED</p>
    <ul class="reasons">
      {#each dataHealth.blocking_reasons as reason}
        <li>{reason}</li>
      {/each}
    </ul>
  </section>
{/if}

<section class="grid-2">
  <article class="panel">
    <p class="eyebrow">INSTRUMENT MASTER</p>
    <h3>IDX Listed Equities</h3>
    <div class="metrics">
      <div><span class="metric-val">{formatNumber(dataHealth?.instruments.total)}</span><span class="label">Total</span></div>
      <div><span class="metric-val">{formatNumber(dataHealth?.instruments.active)}</span><span class="label">Active</span></div>
      <div><span class="metric-val">{formatNumber(dataHealth?.instruments.inactive)}</span><span class="label">Inactive</span></div>
    </div>
    <p class="sub">Last sync: {formatTimestamp(dataHealth?.instruments.last_synced_at)}</p>
  </article>

  <article class="panel">
    <p class="eyebrow">DAILY OHLCV SERIES</p>
    <h3>Coverage &amp; Freshness</h3>
    <div class="metrics">
      <div><span class="metric-val">{formatNumber(dataHealth?.ohlcv.total_bars)}</span><span class="label">Total Bars</span></div>
      <div><span class="metric-val">{formatNumber(dataHealth?.ohlcv.instruments_with_bars)}</span><span class="label">Tickers</span></div>
      <div><span class="metric-val">{dataHealth?.ohlcv.latest_trading_date ?? '-'}</span><span class="label">Latest Date</span></div>
    </div>
    <p class="sub">Status: <span class={badgeClass(dataHealth?.data_stale ? 'warning' : 'ok')}>{dataHealth?.data_stale ? 'stale' : 'fresh'}</span></p>
  </article>
</section>

<section class="panel">
  <p class="eyebrow">PROVIDERS</p>
  <h3>Provider Health &amp; Contract Verification</h3>
  <div class="table-wrap">
    <table class="m-cards">
      <thead>
        <tr><th>Provider</th><th>Role</th><th>API Key</th><th>Contract</th><th>Status</th><th>Failures</th><th>Last Success</th><th>Notes / Error</th></tr>
      </thead>
      <tbody>
        {#if dataHealth && dataHealth.providers.length > 0}
          {#each dataHealth.providers as p}
            <tr>
              <td data-label="Provider"><div><strong>{p.name}</strong><br /><span class="sub">{p.base_url}</span></div></td>
              <td data-label="Role">{p.role}</td>
              <td data-label="API Key"><span class={badgeClass(p.configured ? 'ok' : 'warning')}>{p.configured ? 'set' : 'missing'}</span></td>
              <td data-label="Contract"><span class={badgeClass(p.contract_verified ? 'ok' : 'blocked')}>{p.contract_verified ? 'verified' : 'unverified'}</span></td>
              <td data-label="Status"><span class={badgeClass(p.last_status)}>{p.last_status}</span></td>
              <td data-label="Failures">{p.consecutive_failures}</td>
              <td data-label="Last Success">{formatTimestamp(p.last_success_at)}</td>
              <td data-label="Notes" class="cell-block {p.last_error ? 'err-text' : 'muted'}">{p.last_error || p.notes}</td>
            </tr>
          {/each}
        {:else}
          <tr><td colspan="8" class="muted">No provider info available.</td></tr>
        {/if}
      </tbody>
    </table>
  </div>
</section>

<section class="panel">
  <p class="eyebrow">SERIES SEPARATION</p>
  <h3>Raw vs Adjusted OHLCV Series</h3>
  <div class="table-wrap">
    <table class="m-cards">
      <thead><tr><th>Provider</th><th>Adjustment Type</th><th>Bars</th><th>Tickers</th><th>Latest Date</th></tr></thead>
      <tbody>
        {#if dataHealth && dataHealth.ohlcv.series.length > 0}
          {#each dataHealth.ohlcv.series as s}
            <tr>
              <td data-label="Provider"><strong>{s.provider}</strong></td>
              <td data-label="Adjustment"><span class="badge badge-neutral">{s.adjustment_type}</span></td>
              <td data-label="Bars">{formatNumber(s.bar_count)}</td>
              <td data-label="Tickers">{formatNumber(s.instrument_count)}</td>
              <td data-label="Latest Date">{s.latest_date ?? '-'}</td>
            </tr>
          {/each}
        {:else}
          <tr><td colspan="5" class="muted">No OHLCV series persisted yet.</td></tr>
        {/if}
      </tbody>
    </table>
  </div>
</section>

<section class="panel">
  <p class="eyebrow">AUDIT LOGS</p>
  <h3>Recent Sync Runs</h3>
  <div class="table-wrap">
    <table class="m-cards">
      <thead><tr><th>ID</th><th>Provider</th><th>Type</th><th>Status</th><th>Read / Ins / Upd</th><th>Started</th><th>Error</th></tr></thead>
      <tbody>
        {#if dataHealth && dataHealth.recent_syncs.length > 0}
          {#each dataHealth.recent_syncs as run}
            <tr>
              <td data-label="ID">#{run.id}</td>
              <td data-label="Provider">{run.provider}</td>
              <td data-label="Type">{run.sync_type}</td>
              <td data-label="Status"><span class={badgeClass(run.status)}>{run.status}</span></td>
              <td data-label="Read / Ins / Upd">{formatNumber(run.records_read)} / {formatNumber(run.records_inserted)} / {formatNumber(run.records_updated)}</td>
              <td data-label="Started">{formatTimestamp(run.started_at)}</td>
              <td data-label="Error" class="err-text">{run.error_message || '-'}</td>
            </tr>
          {/each}
        {:else}
          <tr><td colspan="7" class="muted">No sync runs recorded yet.</td></tr>
        {/if}
      </tbody>
    </table>
  </div>
</section>
