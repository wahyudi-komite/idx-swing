<script lang="ts">
  import { onMount } from 'svelte';
  import CandleChart from '../components/CandleChart.svelte';
  import type { CandidateDetail } from '../lib/types';
  import { badgeClass, formatIDR, formatPct, formatTimestamp } from '../lib/format';
  import type { ThemeMode } from '../lib/theme';

  interface Props {
    symbol: string;
    theme?: ThemeMode;
  }

  let { symbol, theme = 'dark' }: Props = $props();
  let querySymbol = $state('');
  let detail: CandidateDetail | null = $state(null);
  let loading = $state(false);
  let err = $state('');

  function idxTick(price: number): number {
    if (price < 200) return 1;
    if (price < 500) return 2;
    if (price < 2000) return 5;
    if (price < 5000) return 10;
    return 25;
  }

  function roundDownTick(price: number): number {
    const t = idxTick(price);
    return Math.max(t, Math.floor(price / t) * t);
  }

  function roundUpTick(price: number): number {
    const t = idxTick(price);
    const rounded = Math.ceil(price / t) * t;
    const nextT = idxTick(rounded);
    return rounded % nextT === 0 ? rounded : Math.ceil(rounded / nextT) * nextT;
  }

  function entryArea(signalClose: string | number | null | undefined): { low: number; high: number; ref: number } | null {
    const ref = Number(signalClose);
    if (!Number.isFinite(ref) || ref <= 0) return null;
    return {
      low: roundDownTick(ref * 0.98),
      high: roundUpTick(ref * 1.01),
      ref: Math.round(ref)
    };
  }

  function buildPlanMetrics(sig: CandidateDetail['signal_history'][number], liveClose: number | null | undefined) {
    const ref = Number(sig.entry_price ?? sig.signal_close);
    const sl = Number(sig.stop_loss_price);
    const tp1 = Number(sig.tp1_price);
    const tp2 = Number(sig.tp2_price);
    if (!Number.isFinite(ref) || ref <= 0 || !Number.isFinite(sl) || !Number.isFinite(tp1) || !Number.isFinite(tp2)) {
      return null;
    }
    const risk = Math.max(0.0001, ref - sl);
    const slPct = ((sl - ref) / ref) * 100;
    const tp1Pct = ((tp1 - ref) / ref) * 100;
    const tp2Pct = ((tp2 - ref) / ref) * 100;
    const rr1 = (tp1 - ref) / risk;
    const rr2 = (tp2 - ref) / risk;

    const span = Math.max(1, tp2 - sl);
    const pctPos = (v: number) => Math.max(0, Math.min(100, ((v - sl) / span) * 100));
    const area = entryArea(sig.signal_close);
    const entryLowPos = area ? pctPos(area.low) : pctPos(ref);
    const entryHighPos = area ? pctPos(area.high) : pctPos(ref);
    const livePos = liveClose && Number.isFinite(liveClose) ? pctPos(liveClose) : null;

    return {
      ref,
      sl,
      tp1,
      tp2,
      slPct,
      tp1Pct,
      tp2Pct,
      rr1,
      rr2,
      area,
      entryPos: pctPos(ref),
      entryLowPos,
      entryHighPos,
      tp1Pos: pctPos(tp1),
      livePos
    };
  }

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
    <div class="field-group">
      <label for="candidate-ticker-input" class="sr-only">IDX Ticker Symbol</label>
      <input id="candidate-ticker-input" placeholder="Ticker e.g. BUMI" bind:value={querySymbol} />
    </div>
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
        <h3>{detail.instrument.symbol}: {detail.instrument.company_name || 'Unnamed Equity'}</h3>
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
      {theme}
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
          <div><span class="label">MA5 / MA20 / MA50</span><strong>{detail.indicators.ma5?.toFixed(1) ?? '-'} / {detail.indicators.ma20?.toFixed(1) ?? '-'} / {detail.indicators.ma50?.toFixed(1) ?? '-'}</strong></div>
          <div><span class="label">RSI(14)</span><strong>{detail.indicators.rsi14?.toFixed(2) ?? '-'}</strong></div>
          <div><span class="label">Relative Volume</span><strong>{detail.indicators.relative_volume ? `${detail.indicators.relative_volume.toFixed(2)}x` : '-'}</strong></div>
          <div><span class="label">Compression (ATR5/20)</span><strong>{detail.indicators.compression_ratio?.toFixed(2) ?? '-'}</strong></div>
          <div><span class="label">20d Support / Res</span><strong>{detail.indicators.support20?.toFixed(1) ?? '-'} / {detail.indicators.resistance20?.toFixed(1) ?? '-'}</strong></div>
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

  {#if detail.signal_history.length > 0}
    {@const latestSig = detail.signal_history[0]}
    {@const plan = buildPlanMetrics(latestSig, detail.indicators?.close)}
    <section class="panel trade-plan-panel">
      <div class="trade-plan-head">
        <div>
          <p class="eyebrow">TRADE PLAN · {latestSig.signal_date}</p>
          <h3>Execution Levels (IDX Tick)</h3>
        </div>
        <div class="trade-plan-meta">
          <span class="tp-chip">Hold max <strong>{latestSig.max_hold_sessions}d</strong></span>
          {#if plan}
            <span class="tp-chip">R:R <strong>1:{plan.rr1.toFixed(1)}</strong> / <strong>1:{plan.rr2.toFixed(1)}</strong></span>
          {/if}
          <span class={badgeClass(latestSig.status)}>{latestSig.status}</span>
        </div>
      </div>

      <div class="trade-plan-grid">
        <div class="tp-box tp-sl">
          <span class="tp-label">Stop Loss</span>
          <strong class="tp-price">{formatIDR(latestSig.stop_loss_price)}</strong>
          <span class="tp-sub">{plan ? `${plan.slPct.toFixed(1)}% risk` : '-'}</span>
        </div>

        <div class="tp-box tp-entry">
          <span class="tp-label">{latestSig.entry_price ? 'Entry Filled' : 'Area Entry'}</span>
          <strong class="tp-price">
            {#if latestSig.entry_price}
              {formatIDR(latestSig.entry_price)}
            {:else if plan?.area}
              {formatIDR(plan.area.low)} – {formatIDR(plan.area.high)}
            {:else}
              {formatIDR(latestSig.signal_close)}
            {/if}
          </strong>
          <span class="tp-sub">
            {#if latestSig.entry_date}
              Filled {latestSig.entry_date}
            {:else}
              Ref close {formatIDR(latestSig.signal_close)}
            {/if}
          </span>
        </div>

        <div class="tp-box tp-tp1">
          <span class="tp-label">Target 1 (TP1)</span>
          <strong class="tp-price">{formatIDR(latestSig.tp1_price)}</strong>
          <span class="tp-sub">{plan ? `+${plan.tp1Pct.toFixed(1)}% · 1:${plan.rr1.toFixed(1)}` : '-'}</span>
        </div>

        <div class="tp-box tp-tp2">
          <span class="tp-label">Target 2 (TP2)</span>
          <strong class="tp-price">{formatIDR(latestSig.tp2_price)}</strong>
          <span class="tp-sub">{plan ? `+${plan.tp2Pct.toFixed(1)}% · 1:${plan.rr2.toFixed(1)}` : '-'}</span>
        </div>
      </div>

      {#if plan}
        <div class="tp-ladder">
          <div class="tp-bar">
            <div class="tp-seg-risk" style="left: 0%; width: {plan.entryPos}%;"></div>
            <div class="tp-seg-reward" style="left: {plan.entryPos}%; width: {100 - plan.entryPos}%;"></div>
            <div
              class="tp-seg-entry"
              style="left: {plan.entryLowPos}%; width: {Math.max(2, plan.entryHighPos - plan.entryLowPos)}%;"
              title="Area Entry"
            ></div>
            <div class="tp-pin tp-pin-tp1" style="left: {plan.tp1Pos}%;" title="TP1"></div>
            {#if plan.livePos !== null}
              <div class="tp-pin tp-pin-live" style="left: {plan.livePos}%;" title="Last Close {formatIDR(detail.indicators?.close)}"></div>
            {/if}
          </div>
          <div class="tp-ladder-labels">
            <span class="c-sl">SL {formatIDR(plan.sl)}</span>
            <span class="c-entry">Entry {plan.area ? `${formatIDR(plan.area.low)}–${formatIDR(plan.area.high)}` : formatIDR(plan.ref)}</span>
            {#if detail.indicators?.close}
              <span class="c-live">Last {formatIDR(detail.indicators.close)}</span>
            {/if}
            <span class="c-tp">TP1 {formatIDR(plan.tp1)} → TP2 {formatIDR(plan.tp2)}</span>
          </div>
        </div>
      {/if}
    </section>
  {/if}

  <section class="panel">
    <p class="eyebrow">SIGNAL LIFECYCLE</p>
    <h3>Historical Signals &amp; Outcomes</h3>
    <div class="table-wrap">
      <table class="m-cards">
        <thead>
          <tr><th>Signal Date</th><th>Score</th><th>Status</th><th>Entry</th><th>SL / TP1 / TP2</th><th>Exit</th><th>Hold</th><th>Net Return</th></tr>
        </thead>
        <tbody>
          {#if detail.signal_history.length === 0}
            <tr><td colspan="8" class="muted">No signals recorded for this symbol.</td></tr>
          {:else}
            {#each detail.signal_history as sig}
              {@const sigArea = entryArea(sig.signal_close)}
              <tr>
                <td data-label="Signal Date">{sig.signal_date}</td>
                <td data-label="Score">{sig.total_score.toFixed(1)}</td>
                <td data-label="Status"><span class={badgeClass(sig.status)}>{sig.status}</span></td>
                <td data-label="Entry">
                  {#if sig.entry_price}
                    {sig.entry_date} ({formatIDR(sig.entry_price)})
                  {:else if sigArea}
                    pending ({formatIDR(sigArea.low)}–{formatIDR(sigArea.high)})
                  {:else}
                    pending ({formatIDR(sig.signal_close)})
                  {/if}
                </td>
                <td data-label="SL / TP1 / TP2">{formatIDR(sig.stop_loss_price)} / {formatIDR(sig.tp1_price)} / {formatIDR(sig.tp2_price)}</td>
                <td data-label="Exit">{sig.exit_date ?? '-'} ({formatIDR(sig.exit_price)})</td>
                <td data-label="Hold">{sig.holding_sessions}d</td>
                <td data-label="Net Return">{formatPct(sig.net_return_pct, true)}</td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
  </section>
{/if}
