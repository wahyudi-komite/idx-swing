<script lang="ts">
  import { onMount } from 'svelte';
  import CandleChart from '../components/CandleChart.svelte';
  import type { CandidateDetail } from '../lib/types';
  import { badgeClass, formatIDR, formatPct, formatTimestamp } from '../lib/format';

  interface Props {
    symbol: string;
  }

  let { symbol }: Props = $props();
  let querySymbol = $state('');
  let detail: CandidateDetail | null = $state(null);
  let loading = $state(false);
  let err = $state('');

  async function fetchCandidate(sym: string) {
    const clean = sym.trim().toUpperCase();
    if (!clean) return;
    loading = true;
    err = '';
    try {
      const res = await fetch(`/api/v1/candidates/${encodeURIComponent(clean)}`);
      if (!res.ok) {
        const j = await res.json().catch(() => ({}));
        throw new Error(j.error || `HTTP ${res.status}`);
      }
      detail = await res.json();
    } catch (e) {
      detail = null;
      err = e instanceof Error ? e.message : 'Unable to load candidate detail';
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    if (symbol) {
      querySymbol = symbol;
      fetchCandidate(symbol);
    }
  });

  $effect(() => {
    if (symbol && symbol !== querySymbol) {
      querySymbol = symbol;
      fetchCandidate(symbol);
    }
  });
</script>

<div class="view-head">
  <div>
    <p class="eyebrow">WATCHLIST / CANDIDATE DETAIL</p>
    <h2>Price Action, Technical Context &amp; Signal Lifecycle</h2>
  </div>
  <form
    class="controls"
    onsubmit={(e) => {
      e.preventDefault();
      fetchCandidate(querySymbol);
    }}
  >
    <input placeholder="Ticker e.g. BUMI" bind:value={querySymbol} />
    <button class="btn" type="submit" disabled={loading}>{loading ? 'Loading…' : 'Inspect'}</button>
  </form>
</div>

{#if err}
  <section class="panel alert-err"><p>{err}</p></section>
{/if}

{#if !detail && !loading && !err}
  <section class="panel">
    <p class="muted">Enter an IDX ticker symbol above or click a candidate from the Daily Scanner to inspect persisted candlesticks, MAs, RSI(14), compression context, and signal history.</p>
  </section>
{/if}

{#if detail}
  <section class="panel">
    <div class="section-head">
      <div>
        <p class="eyebrow">{detail.instrument.exchange_code} · {detail.instrument.asset_class}</p>
        <h3>{detail.instrument.symbol} — {detail.instrument.company_name || 'Unnamed Equity'}</h3>
        <p class="sub">
          Source: <strong>{detail.provider}</strong> ({detail.adjustment_type}) · Last instrument sync:
          {formatTimestamp(detail.instrument.last_synced_at)}
        </p>
      </div>
      <div class="header-actions">
        <span class={badgeClass(detail.instrument.is_active ? 'ok' : 'blocked')}>
          {detail.instrument.is_active ? 'active' : 'inactive'}
        </span>
        {#if detail.instrument.special_notation}
          <span class="badge badge-err">Notation: {detail.instrument.special_notation}</span>
        {/if}
      </div>
    </div>

    <CandleChart
      series={detail.chart_series}
      support20={detail.indicators?.support20 ?? null}
      resistance20={detail.indicators?.resistance20 ?? null}
    />
    <p class="sub" style="margin-top:10px">{detail.explanation_note}</p>
  </section>

  {#if detail.indicators}
    <section class="grid-2">
      <article class="panel">
        <p class="eyebrow">TECHNICAL SNAPSHOT ({detail.indicators.as_of_date})</p>
        <h3>Indicators &amp; Structure</h3>
        <div class="kv-grid">
          <div><span class="label">Close</span><strong>{formatIDR(detail.indicators.close)}</strong></div>
          <div><span class="label">MA5 / MA20 / MA50</span><strong>{detail.indicators.ma5?.toFixed(1) ?? '—'} / {detail.indicators.ma20?.toFixed(1) ?? '—'} / {detail.indicators.ma50?.toFixed(1) ?? '—'}</strong></div>
          <div><span class="label">RSI(14)</span><strong>{detail.indicators.rsi14?.toFixed(2) ?? '—'}</strong></div>
          <div><span class="label">Relative Volume</span><strong>{detail.indicators.relative_volume ? `${detail.indicators.relative_volume.toFixed(2)}x` : '—'}</strong></div>
          <div><span class="label">Compression (ATR5/20)</span><strong>{detail.indicators.compression_ratio?.toFixed(2) ?? '—'}</strong></div>
          <div><span class="label">20d Support / Res</span><strong>{detail.indicators.support20?.toFixed(1) ?? '—'} / {detail.indicators.resistance20?.toFixed(1) ?? '—'}</strong></div>
          <div><span class="label">Higher-Low Structure</span><strong>{detail.indicators.higher_low_detected ? 'Yes' : 'No'}</strong></div>
          <div><span class="label">Median 20d Value</span><strong>{formatIDR(detail.indicators.median_value_traded20)}</strong></div>
        </div>
      </article>

      <article class="panel">
        <p class="eyebrow">LATEST SCAN EVALUATION</p>
        <h3>Score &amp; Evidence</h3>
        {#if detail.latest_result}
          <p>
            Score: <strong>{detail.latest_result.total_score.toFixed(1)}/100</strong>
            <span class={badgeClass(detail.latest_result.score_band)}>{detail.latest_result.score_band}</span>
          </p>
          {#if detail.latest_result.evidence.length > 0}
            <ul class="evidence-list">
              {#each detail.latest_result.evidence as ev}
                <li><strong>{ev.code}</strong> (+{ev.points}): {ev.detail}</li>
              {/each}
            </ul>
          {/if}
          {#if detail.latest_result.rejection_reasons.length > 0}
            <ul class="warn-list">
              {#each detail.latest_result.rejection_reasons as r}
                <li><code>{r.code}</code>: {r.message}</li>
              {/each}
            </ul>
          {/if}
        {:else}
          <p class="muted">No scan evaluation recorded for this ticker yet.</p>
        {/if}
      </article>
    </section>
  {/if}

  <section class="panel">
    <p class="eyebrow">SIGNAL LIFECYCLE</p>
    <h3>Historical Signals &amp; Outcomes</h3>
    <div class="table-wrap">
      <table>
        <thead>
          <tr><th>Signal Date</th><th>Score</th><th>Status</th><th>Entry</th><th>SL / TP1 / TP2</th><th>Exit</th><th>Hold</th><th>Net Return</th></tr>
        </thead>
        <tbody>
          {#if detail.signal_history.length === 0}
            <tr><td colspan="8" class="muted">No signals recorded for this symbol.</td></tr>
          {:else}
            {#each detail.signal_history as sig}
              <tr>
                <td>{sig.signal_date}</td>
                <td>{sig.total_score.toFixed(1)}</td>
                <td><span class={badgeClass(sig.status)}>{sig.status}</span></td>
                <td>{sig.entry_date ?? 'pending'} ({formatIDR(sig.entry_price)})</td>
                <td>{formatIDR(sig.stop_loss_price)} / {formatIDR(sig.tp1_price)} / {formatIDR(sig.tp2_price)}</td>
                <td>{sig.exit_date ?? '—'} ({formatIDR(sig.exit_price)})</td>
                <td>{sig.holding_sessions}d</td>
                <td>{formatPct(sig.net_return_pct, true)}</td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
  </section>
{/if}
