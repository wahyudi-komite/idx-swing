<script lang="ts">
  import { onMount } from 'svelte';
  import EquityChart from '../components/EquityChart.svelte';
  import type { BacktestRun } from '../lib/types';
  import { badgeClass, formatNumber, formatPct, formatTimestamp } from '../lib/format';
  import type { ThemeMode } from '../lib/theme';

  interface Props {
    theme?: ThemeMode;
  }

  let { theme = 'dark' }: Props = $props();

  let runs: BacktestRun[] = $state([]);
  let selected: BacktestRun | null = $state(null);
  let loading = $state(true);
  let err = $state('');
  let triggerMsg = $state('');

  // Form state for background backtest trigger
  let btName = $state('IDX Baseline Walk-Forward');
  let symbolFilter = $state('');
  let startDate = $state('2026-08-20');
  let endDate = $state('2026-12-18');
  let walkForward = $state(true);
  let adminToken = $state('');
  let triggering = $state(false);

  async function loadRuns() {
    loading = true;
    err = '';
    try {
      const res = await fetch('/api/v1/backtests?limit=20');
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const j = await res.json();
      runs = j.items || [];
      if (runs.length > 0 && !selected) {
        await loadDetail(runs[0].id);
      }
    } catch (e) {
      err = e instanceof Error ? e.message : 'Unable to load backtests';
    } finally {
      loading = false;
    }
  }

  async function loadDetail(id: number) {
    try {
      const res = await fetch(`/api/v1/backtests/${id}`);
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      selected = await res.json();
    } catch (e) {
      err = e instanceof Error ? e.message : 'Unable to load backtest detail';
    }
  }

  async function triggerRun(e: SubmitEvent) {
    e.preventDefault();
    triggering = true;
    triggerMsg = '';
    err = '';
    try {
      const headers: Record<string, string> = { 'Content-Type': 'application/json' };
      if (adminToken.trim()) {
        headers['X-Admin-Token'] = adminToken.trim();
      }
      const res = await fetch('/api/v1/backtests', {
        method: 'POST',
        headers,
        body: JSON.stringify({
          name: btName,
          symbol: symbolFilter.trim().toUpperCase(),
          start_date: startDate,
          end_date: endDate,
          walk_forward: walkForward
        })
      });
      const j = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(j.error || `HTTP ${res.status}`);
      triggerMsg = `Backtest #${j.run_id} queued in background. Refresh shortly for results.`;
      await loadRuns();
    } catch (ex) {
      err = ex instanceof Error ? ex.message : 'Failed to trigger backtest';
    } finally {
      triggering = false;
    }
  }

  onMount(loadRuns);
</script>

<div class="view-head">
  <div>
    <p class="eyebrow">PHASE 4 · RESEARCH VALIDATION</p>
    <h2>Backtesting &amp; Walk-Forward Evaluation</h2>
  </div>
  <button type="button" class="btn" onclick={loadRuns} disabled={loading}>Refresh</button>
</div>

{#if err}<section class="panel alert-err"><p>{err}</p></section>{/if}
{#if triggerMsg}<section class="panel alert-ok"><p>{triggerMsg}</p></section>{/if}

<section class="panel">
  <p class="eyebrow">RUN NEW BACKTEST (BACKGROUND JOB)</p>
  <form class="bt-form" onsubmit={triggerRun}>
    <div class="field-group">
      <label for="bt-name">Run Name</label>
      <input id="bt-name" placeholder="Run Name" bind:value={btName} required />
    </div>
    <div class="field-group">
      <label for="bt-symbol">Symbol (optional)</label>
      <input id="bt-symbol" placeholder="e.g. INDO (blank = all)" bind:value={symbolFilter} />
    </div>
    <div class="field-group">
      <label for="bt-start">Start Date</label>
      <input id="bt-start" type="date" bind:value={startDate} required />
    </div>
    <div class="field-group">
      <label for="bt-end">End Date</label>
      <input id="bt-end" type="date" bind:value={endDate} required />
    </div>
    <label class="inline-check"><input type="checkbox" bind:checked={walkForward} /> Walk-Forward</label>
    <div class="field-group">
      <label for="bt-admin-token">Admin Token</label>
      <input id="bt-admin-token" type="password" placeholder="Admin Token" bind:value={adminToken} />
    </div>
    <button class="btn" type="submit" disabled={triggering}>{triggering ? 'Queuing…' : 'Run Backtest'}</button>
  </form>
</section>

<section class="panel">
  <p class="eyebrow">PERSISTED BACKTEST RUNS</p>
  <div class="table-wrap">
    <table class="m-cards">
      <thead>
        <tr><th>ID</th><th>Name</th><th>Range</th><th>Status</th><th>Trades</th><th>Win Rate</th><th>Avg Net</th><th>Max DD</th><th>Actions</th></tr>
      </thead>
      <tbody>
        {#if runs.length === 0}
          <tr><td colspan="9" class="muted">No backtest runs stored yet. Sync historical OHLCV data, then run a backtest above or via CLI (`idx-scanner backtest`).</td></tr>
        {:else}
          {#each runs as r}
            <tr>
              <td data-label="ID">#{r.id}</td>
              <td data-label="Name"><div><strong>{r.name}</strong><br /><span class="sub">{r.provider} ({r.adjustment_type}) · {formatTimestamp(r.started_at)}</span></div></td>
              <td data-label="Range">{r.start_date} → {r.end_date}</td>
              <td data-label="Status"><span class={badgeClass(r.status)}>{r.status}</span></td>
              <td data-label="Trades">{r.summary?.completed_trades ?? 0}</td>
              <td data-label="Win Rate">{formatPct(r.summary?.win_rate_pct)}</td>
              <td data-label="Avg Net">{formatPct(r.summary?.avg_net_return_pct, true)}</td>
              <td data-label="Max DD">{formatPct(r.summary?.max_drawdown_pct)}</td>
              <td data-label="Actions" class="action-cell">
                <button type="button" class="btn-secondary" onclick={() => loadDetail(r.id)}>Inspect</button>
                <a class="link-btn" href={`/api/v1/backtests/${r.id}/export.csv`} download>CSV</a>
              </td>
            </tr>
          {/each}
        {/if}
      </tbody>
    </table>
  </div>
</section>

{#if selected && selected.summary}
  <section class="panel">
    <div class="section-head">
      <div>
        <p class="eyebrow">BACKTEST REPORT #{selected.id}</p>
        <h3>{selected.name} ({selected.start_date} → {selected.end_date})</h3>
      </div>
      <a class="btn-secondary" href={`/api/v1/backtests/${selected.id}/export.csv`} download>Export Trades CSV</a>
    </div>

    {#if selected.coverage_disclosure}
      <div class="disclosure">
        <p><strong>Execution Assumptions:</strong> {selected.coverage_disclosure.execution_assumptions}</p>
        <p><strong>Survivorship Note:</strong> {selected.coverage_disclosure.survivorship_note}</p>
        {#if selected.coverage_disclosure.limited_history_warning}
          <p class="warn-text"><strong>Data Limitation:</strong> {selected.coverage_disclosure.limited_history_warning}</p>
        {/if}
      </div>
    {/if}

    <div class="grid-4" style="margin-top:14px">
      <div class="mini-stat"><span class="label">Signals / Completed</span><strong>{selected.summary.signal_count} / {selected.summary.completed_trades}</strong></div>
      <div class="mini-stat"><span class="label">Win Rate</span><strong>{formatPct(selected.summary.win_rate_pct)}</strong></div>
      <div class="mini-stat"><span class="label">TP1 / TP2 Hit Rate</span><strong>{formatPct(selected.summary.tp1_hit_rate_pct)} / {formatPct(selected.summary.tp2_hit_rate_pct)}</strong></div>
      <div class="mini-stat"><span class="label">Stop-Loss / Expiry</span><strong>{formatPct(selected.summary.stop_loss_rate_pct)} / {formatPct(selected.summary.expiry_rate_pct)}</strong></div>
      <div class="mini-stat"><span class="label">Avg / Median Net</span><strong>{formatPct(selected.summary.avg_net_return_pct, true)} / {formatPct(selected.summary.median_net_return_pct, true)}</strong></div>
      <div class="mini-stat"><span class="label">Profit Factor / Expectancy</span><strong>{selected.summary.profit_factor.toFixed(2)} / {formatPct(selected.summary.expectancy_pct, true)}</strong></div>
      <div class="mini-stat"><span class="label">Max Drawdown</span><strong>{formatPct(selected.summary.max_drawdown_pct)}</strong></div>
      <div class="mini-stat"><span class="label">Avg MAE / MFE / Hold</span><strong>{formatPct(selected.summary.avg_mae_pct)} / {formatPct(selected.summary.avg_mfe_pct)} / {selected.summary.avg_holding_sessions.toFixed(1)}d</strong></div>
    </div>

    {#if selected.equity_curve && selected.equity_curve.length > 0}
      <h4 style="margin:18px 0 8px">Simulated Portfolio Equity Curve</h4>
      <EquityChart points={selected.equity_curve} {theme} />
    {/if}

    {#if selected.walk_forward && selected.walk_forward.folds.length > 0}
      <h4 style="margin:18px 0 8px">Walk-Forward Out-of-Sample Splits ({selected.walk_forward.method})</h4>
      <p class="sub" style="margin-bottom:8px">{selected.walk_forward.note}</p>
      <div class="table-wrap">
        <table class="m-cards">
          <thead><tr><th>Fold</th><th>Train Span</th><th>OOS Test Span</th><th>Trades</th><th>Win Rate</th><th>Avg Net</th><th>Profit Factor</th></tr></thead>
          <tbody>
            {#each selected.walk_forward.folds as fold}
              <tr>
                <td data-label="Fold"><strong>{fold.name}</strong></td>
                <td data-label="Train Span">{fold.train_start} → {fold.train_end}</td>
                <td data-label="OOS Test Span">{fold.test_start} → {fold.test_end}</td>
                <td data-label="Trades">{formatNumber(fold.out_of_sample_metrics.completed_trades)}</td>
                <td data-label="Win Rate">{formatPct(fold.out_of_sample_metrics.win_rate_pct)}</td>
                <td data-label="Avg Net">{formatPct(fold.out_of_sample_metrics.avg_net_return_pct, true)}</td>
                <td data-label="Profit Factor">{fold.out_of_sample_metrics.profit_factor.toFixed(2)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </section>
{/if}
