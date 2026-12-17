<script lang="ts">
  import { onMount } from 'svelte';
  import type { DataHealth, SystemHealth } from './lib/types';

  let health: SystemHealth | null = $state(null);
  let dataHealth: DataHealth | null = $state(null);
  let loading = $state(true);
  let apiError = $state('');
  let lastRefreshed = $state('');

  function formatTimestamp(iso: string | null | undefined): string {
    if (!iso) return 'Never';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return iso;
    return d.toLocaleString('id-ID', {
      timeZone: 'Asia/Jakarta',
      year: 'numeric',
      month: 'short',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit'
    }) + ' WIB';
  }

  function formatNumber(n: number | null | undefined): string {
    if (n === null || n === undefined) return '0';
    return new Intl.NumberFormat('id-ID').format(n);
  }

  function badgeClass(status: string): string {
    switch (status.toLowerCase()) {
      case 'ok':
      case 'connected':
      case 'healthy':
      case 'success':
      case 'ready':
        return 'badge badge-ok';
      case 'degraded':
      case 'partial':
      case 'running':
      case 'warning':
        return 'badge badge-warn';
      case 'failing':
      case 'failed':
      case 'unavailable':
      case 'blocked':
        return 'badge badge-err';
      default:
        return 'badge badge-neutral';
    }
  }

  async function refresh() {
    loading = true;
    apiError = '';
    try {
      const [hRes, dhRes] = await Promise.all([
        fetch('/api/health'),
        fetch('/api/v1/data-health')
      ]);

      // Both endpoints return structured JSON even on 503 degraded states.
      const hContent = hRes.headers.get('content-type') || '';
      if (hContent.includes('application/json')) {
        health = await hRes.json();
      } else if (!hRes.ok) {
        throw new Error(`Health endpoint returned HTTP ${hRes.status}`);
      }

      const dhContent = dhRes.headers.get('content-type') || '';
      if (dhContent.includes('application/json')) {
        dataHealth = await dhRes.json();
      } else if (!dhRes.ok) {
        throw new Error(`Data health endpoint returned HTTP ${dhRes.status}`);
      }

      lastRefreshed = new Date().toLocaleTimeString('id-ID', {
        timeZone: 'Asia/Jakarta',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit'
      }) + ' WIB';
    } catch (e) {
      apiError = e instanceof Error ? e.message : 'Unable to reach backend API';
    } finally {
      loading = false;
    }
  }

  onMount(refresh);
</script>

<svelte:head>
  <title>IDX Penny Stock Swing Scanner — Data Health</title>
</svelte:head>

<main>
  <header class="topbar">
    <div>
      <p class="eyebrow">PHASE 1 · DATA FOUNDATION</p>
      <h1>IDX Penny Stock Swing Scanner</h1>
      <p class="muted">Early Accumulation · Rp50–250 Daily Research Scanner (Asia/Jakarta)</p>
    </div>
    <div class="header-actions">
      <span class="pill">Phase 1</span>
      <button class="btn" onclick={refresh} disabled={loading}>
        {loading ? 'Refreshing…' : 'Refresh'}
      </button>
    </div>
  </header>

  {#if apiError}
    <section class="panel alert-err">
      <h2>Backend API unreachable</h2>
      <p>{apiError}</p>
      <p class="muted">Ensure the Go backend (`idx-scanner serve`) is running and proxied at <code>/api</code>.</p>
    </section>
  {/if}

  <section class="panel status-strip">
    <div class="status-item">
      <span class="label">API Service</span>
      <span class={badgeClass(health?.api ?? 'unknown')}>{health?.api ?? (loading ? 'checking' : 'offline')}</span>
    </div>
    <div class="status-item">
      <span class="label">MySQL 8 Database</span>
      <span class={badgeClass(health?.database ?? 'unknown')}>{health?.database ?? 'unknown'}</span>
    </div>
    <div class="status-item">
      <span class="label">Scanner Data Gate</span>
      <span class={badgeClass(dataHealth?.scan_ready ? 'ready' : 'blocked')}>
        {dataHealth ? (dataHealth.scan_ready ? 'scan ready' : 'blocked') : 'unknown'}
      </span>
    </div>
    <div class="status-item">
      <span class="label">Expected Session</span>
      <strong>{dataHealth?.expected_trading_date ?? '—'}</strong>
    </div>
    <div class="status-item">
      <span class="label">Last Checked</span>
      <span class="muted">{lastRefreshed || '—'}</span>
    </div>
  </section>

  {#if dataHealth && !dataHealth.scan_ready && dataHealth.blocking_reasons.length > 0}
    <section class="panel alert-warn">
      <p class="eyebrow">DATA QUALITY GATE — SIGNALS BLOCKED</p>
      <h3>Scanner will not emit signals until these requirements pass</h3>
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
        <div>
          <span class="metric-val">{formatNumber(dataHealth?.instruments.total)}</span>
          <span class="label">Total Stored</span>
        </div>
        <div>
          <span class="metric-val">{formatNumber(dataHealth?.instruments.active)}</span>
          <span class="label">Active</span>
        </div>
        <div>
          <span class="metric-val">{formatNumber(dataHealth?.instruments.inactive)}</span>
          <span class="label">Inactive / Historical</span>
        </div>
      </div>
      <p class="meta">Last sync: <strong>{formatTimestamp(dataHealth?.instruments.last_synced_at)}</strong></p>
    </article>

    <article class="panel">
      <p class="eyebrow">DAILY OHLCV SERIES</p>
      <h3>Market Data Coverage</h3>
      <div class="metrics">
        <div>
          <span class="metric-val">{formatNumber(dataHealth?.ohlcv.total_bars)}</span>
          <span class="label">Total Bars</span>
        </div>
        <div>
          <span class="metric-val">{formatNumber(dataHealth?.ohlcv.instruments_with_bars)}</span>
          <span class="label">Tickers Covered</span>
        </div>
        <div>
          <span class="metric-val">{dataHealth?.ohlcv.latest_trading_date ?? '—'}</span>
          <span class="label">Latest Stored Date</span>
        </div>
      </div>
      <p class="meta">
        Freshness:
        <span class={badgeClass(dataHealth?.data_stale ? 'warning' : 'ok')}>
          {dataHealth?.data_stale ? 'stale / incomplete' : 'up to date'}
        </span>
      </p>
    </article>
  </section>

  <section class="panel">
    <div class="section-head">
      <div>
        <p class="eyebrow">MARKET DATA PROVIDERS</p>
        <h2>Provider Health &amp; Contract Verification</h2>
      </div>
      <span class="muted">Primary: {health?.primary_provider ?? 'datacedar'} · Fallback: {health?.fallback_provider ?? 'apicoid'}</span>
    </div>

    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Provider</th>
            <th>Role</th>
            <th>API Key</th>
            <th>Live Contract</th>
            <th>Health</th>
            <th>Failures</th>
            <th>Last Success</th>
            <th>Notes / Error</th>
          </tr>
        </thead>
        <tbody>
          {#if dataHealth && dataHealth.providers.length > 0}
            {#each dataHealth.providers as prov}
              <tr>
                <td><strong>{prov.name}</strong><br /><span class="sub">{prov.base_url}</span></td>
                <td><span class="badge badge-neutral">{prov.role}</span></td>
                <td><span class={badgeClass(prov.configured ? 'ok' : 'warning')}>{prov.configured ? 'configured' : 'missing'}</span></td>
                <td><span class={badgeClass(prov.contract_verified ? 'ok' : 'blocked')}>{prov.contract_verified ? 'verified' : 'unverified'}</span></td>
                <td><span class={badgeClass(prov.last_status)}>{prov.last_status}</span></td>
                <td>{prov.consecutive_failures}</td>
                <td>{formatTimestamp(prov.last_success_at)}</td>
                <td>
                  {#if prov.last_error}
                    <span class="err-text">{prov.last_error}</span>
                  {:else}
                    <span class="muted">{prov.notes}</span>
                  {/if}
                </td>
              </tr>
            {/each}
          {:else}
            <tr><td colspan="8" class="muted">No provider metadata available.</td></tr>
          {/if}
        </tbody>
      </table>
    </div>
  </section>

  <section class="panel">
    <p class="eyebrow">DATA INTEGRITY</p>
    <h2>Stored OHLCV Series (Raw vs Adjusted)</h2>
    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Provider</th>
            <th>Adjustment Type</th>
            <th>Bars</th>
            <th>Tickers</th>
            <th>Latest Trading Date</th>
          </tr>
        </thead>
        <tbody>
          {#if dataHealth && dataHealth.ohlcv.series.length > 0}
            {#each dataHealth.ohlcv.series as s}
              <tr>
                <td><strong>{s.provider}</strong></td>
                <td><span class="badge badge-neutral">{s.adjustment_type}</span></td>
                <td>{formatNumber(s.bar_count)}</td>
                <td>{formatNumber(s.instrument_count)}</td>
                <td>{s.latest_date ?? '—'}</td>
              </tr>
            {/each}
          {:else}
            <tr><td colspan="5" class="muted">No OHLCV series stored yet. Raw and adjusted series will be tracked separately here.</td></tr>
          {/if}
        </tbody>
      </table>
    </div>
  </section>

  <section class="panel">
    <p class="eyebrow">SYNCHRONIZATION AUDIT</p>
    <h2>Recent Sync Runs</h2>
    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>Provider</th>
            <th>Type</th>
            <th>Status</th>
            <th>Read / Ins / Upd</th>
            <th>Started</th>
            <th>Finished</th>
            <th>Error</th>
          </tr>
        </thead>
        <tbody>
          {#if dataHealth && dataHealth.recent_syncs.length > 0}
            {#each dataHealth.recent_syncs as run}
              <tr>
                <td>#{run.id}</td>
                <td>{run.provider}</td>
                <td>{run.sync_type}</td>
                <td><span class={badgeClass(run.status)}>{run.status}</span></td>
                <td>{formatNumber(run.records_read)} / {formatNumber(run.records_inserted)} / {formatNumber(run.records_updated)}</td>
                <td>{formatTimestamp(run.started_at)}</td>
                <td>{formatTimestamp(run.finished_at)}</td>
                <td class="err-text">{run.error_message || '—'}</td>
              </tr>
            {/each}
          {:else}
            <tr><td colspan="8" class="muted">No sync runs recorded yet.</td></tr>
          {/if}
        </tbody>
      </table>
    </div>
  </section>

  <footer class="foot">
    <span>Research &amp; screening tool only — not investment advice or a return guarantee.</span>
    <span>Version: {health?.version ?? '0.1.0-phase1'}</span>
  </footer>
</main>
