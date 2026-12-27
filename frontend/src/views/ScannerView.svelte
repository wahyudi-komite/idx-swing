<script lang="ts">
  import { onMount } from 'svelte';
  import type { ScanResult, ScanRun } from '../lib/types';
  import { badgeClass, formatIDR } from '../lib/format';

  interface Props {
    onSelectSymbol: (symbol: string) => void;
  }

  let { onSelectSymbol }: Props = $props();
  let runs: ScanRun[] = $state([]);
  let selectedRunId: number | null = $state(null);
  let activeRun: ScanRun | null = $state(null);
  let results: ScanResult[] = $state([]);
  let minScore = $state(75);
  let includeRejected = $state(false);
  let loading = $state(true);
  let err = $state('');

  async function loadRuns() {
    loading = true;
    err = '';
    try {
      const rRes = await fetch('/api/v1/scans?limit=20');
      if (rRes.ok) {
        const j = await rRes.json();
        runs = j.items || [];
        if (runs.length > 0 && selectedRunId === null) {
          selectedRunId = runs[0].id;
        }
      }
      await loadResults();
    } catch (e) {
      err = e instanceof Error ? e.message : 'Unable to load scan history';
    } finally {
      loading = false;
    }
  }

  async function loadResults() {
    loading = true;
    err = '';
    try {
      if (selectedRunId) {
        activeRun = runs.find((r) => r.id === selectedRunId) ?? null;
        const res = await fetch(
          `/api/v1/scans/${selectedRunId}/results?min_score=${minScore}&include_rejected=${includeRejected}`
        );
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const j = await res.json();
        results = j.items || [];
      } else {
        const res = await fetch(`/api/v1/scans/latest?min_score=${minScore}&include_rejected=${includeRejected}`);
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const j = await res.json();
        activeRun = j.scan;
        results = j.results || [];
      }
    } catch (e) {
      err = e instanceof Error ? e.message : 'Unable to load scan results';
    } finally {
      loading = false;
    }
  }

  onMount(loadRuns);
</script>

<div class="view-head">
  <div>
    <p class="eyebrow">DAILY SCANNER</p>
    <h2>Ranked Candidates &amp; Score Breakdown</h2>
  </div>
  <div class="controls">
    {#if runs.length > 0}
      <div class="field-group">
        <label for="scan-run-select">Scan Run</label>
        <select id="scan-run-select" bind:value={selectedRunId} onchange={loadResults}>
          {#each runs as r}
            <option value={r.id}>#{r.id} · {r.scan_date} ({r.qualified_count} qual)</option>
          {/each}
        </select>
      </div>
    {/if}
    <label class="inline-field">
      Min Score
      <input type="number" min="0" max="100" step="5" bind:value={minScore} onchange={loadResults} />
    </label>
    <label class="inline-check">
      <input type="checkbox" bind:checked={includeRejected} onchange={loadResults} />
      Show Rejected
    </label>
    <button type="button" class="btn" onclick={loadResults} disabled={loading}>Refresh</button>
  </div>
</div>

{#if err}
  <section class="panel alert-err"><p>{err}</p></section>
{/if}

{#if activeRun}
  <section class="panel meta-bar">
    <span>Scan Date: <strong>{activeRun.scan_date}</strong></span>
    <span>Strategy: <strong>{activeRun.strategy_version || `config #${activeRun.strategy_config_id}`}</strong></span>
    <span>Series: <strong>{activeRun.provider} ({activeRun.adjustment_type})</strong></span>
    <span>Qualified: <strong>{activeRun.qualified_count}</strong> / Eligible {activeRun.eligible_count} / Universe {activeRun.universe_count}</span>
  </section>
{/if}

{#if results.length === 0 && !loading}
  <section class="panel">
    <p class="muted">No candidates match the current filter. Filters are never relaxed to pad the candidate list.</p>
  </section>
{:else}
  <div class="stack">
    {#each results as item}
      <article class="panel candidate-card">
        <div class="cand-header">
          <div>
            <div class="cand-title">
              {#if item.rank_position}
                <span class="rank-chip">#{item.rank_position}</span>
              {/if}
              <button type="button" class="sym-link" onclick={() => onSelectSymbol(item.symbol)}>{item.symbol}</button>
              <span class="muted">{item.company_name}</span>
              <span class={badgeClass(item.score_band)}>{item.score_band}</span>
            </div>
            <p class="sub">
              Session {item.trading_date} · Close <strong>{formatIDR(item.close_price)}</strong> · Median 20d Value
              <strong>{formatIDR(item.median_value_traded)}</strong> · Active {item.active_sessions_20d}/20 sessions
            </p>
          </div>
          <div class="right">
            <div class="big-score">{item.total_score.toFixed(1)}<span class="sub">/100</span></div>
            <button type="button" class="btn-secondary" onclick={() => onSelectSymbol(item.symbol)}>Inspect Chart</button>
          </div>
        </div>

        {#if !item.hard_filter_passed}
          <div class="reject-box">
            <strong>Hard Filter Rejections:</strong>
            <ul>
              {#each item.rejection_reasons as rej}
                <li><code>{rej.code}</code>: {rej.message}</li>
              {/each}
            </ul>
          </div>
        {:else}
          <div class="score-bars">
            <div><span>Trend ({item.component_scores.trend}/25)</span><progress max="25" value={item.component_scores.trend}></progress></div>
            <div><span>Accum ({item.component_scores.accumulation}/25)</span><progress max="25" value={item.component_scores.accumulation}></progress></div>
            <div><span>Momentum ({item.component_scores.momentum}/15)</span><progress max="15" value={item.component_scores.momentum}></progress></div>
            <div><span>Breakout ({item.component_scores.breakout}/20)</span><progress max="20" value={item.component_scores.breakout}></progress></div>
            <div><span>Liquidity ({item.component_scores.liquidity}/15)</span><progress max="15" value={item.component_scores.liquidity}></progress></div>
          </div>

          {#if item.evidence.length > 0}
            <div class="tags">
              {#each item.evidence as ev}
                <span class="ev-tag" title={ev.detail}>{ev.code} (+{ev.points})</span>
              {/each}
            </div>
          {/if}

          {#if item.risk_warnings.length > 0}
            <ul class="warn-list">
              {#each item.risk_warnings as w}
                <li><strong>Warning:</strong> {w}</li>
              {/each}
            </ul>
          {/if}
        {/if}
      </article>
    {/each}
  </div>
{/if}
