<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import {
    CandlestickSeries,
    ColorType,
    HistogramSeries,
    LineSeries,
    createChart,
    type IChartApi
  } from 'lightweight-charts';
  import type { ChartPoint } from '../lib/types';
  import { getChartPalette, type ThemeMode } from '../lib/theme';

  interface Props {
    series: ChartPoint[];
    support20?: number | null;
    resistance20?: number | null;
    theme?: ThemeMode;
  }

  let { series, support20 = null, resistance20 = null, theme = 'dark' }: Props = $props();

  let priceEl: HTMLDivElement | undefined = $state();
  let rsiEl: HTMLDivElement | undefined = $state();
  let priceChart: IChartApi | null = null;
  let rsiChart: IChartApi | null = null;
  let ro: ResizeObserver | null = null;

  function renderCharts() {
    cleanup();
    if (!priceEl || !rsiEl || series.length === 0) return;

    const pal = getChartPalette(theme);
    const baseOpts = {
      layout: {
        background: { type: ColorType.Solid, color: pal.bg },
        textColor: pal.text
      },
      grid: {
        vertLines: { color: pal.grid },
        horzLines: { color: pal.grid }
      },
      rightPriceScale: { borderColor: pal.border },
      timeScale: { borderColor: pal.border, timeVisible: false }
    };

    const isMobile = typeof window !== 'undefined' && window.innerWidth <= 680;
    priceChart = createChart(priceEl, {
      ...baseOpts,
      width: priceEl.clientWidth || 340,
      height: isMobile ? 260 : 360
    });

    const candles = priceChart.addSeries(CandlestickSeries, {
      upColor: pal.up,
      downColor: pal.down,
      borderVisible: false,
      wickUpColor: pal.up,
      wickDownColor: pal.down
    });
    candles.setData(
      series.map((p) => ({
        time: p.date,
        open: p.open,
        high: p.high,
        low: p.low,
        close: p.close
      }))
    );

    if (resistance20) {
      candles.createPriceLine({
        price: resistance20,
        color: pal.res,
        lineWidth: 1,
        lineStyle: 2,
        axisLabelVisible: true,
        title: 'Res20'
      });
    }
    if (support20) {
      candles.createPriceLine({
        price: support20,
        color: pal.sup,
        lineWidth: 1,
        lineStyle: 2,
        axisLabelVisible: true,
        title: 'Sup20'
      });
    }

    const volSeries = priceChart.addSeries(HistogramSeries, {
      priceFormat: { type: 'volume' },
      priceScaleId: ''
    });
    volSeries.priceScale().applyOptions({
      scaleMargins: { top: 0.78, bottom: 0 }
    });
    volSeries.setData(
      series.map((p) => ({
        time: p.date,
        value: p.volume,
        color: p.close >= p.open ? pal.volUp : pal.volDown
      }))
    );

    const ma5 = priceChart.addSeries(LineSeries, { color: pal.ma5, lineWidth: 1, title: 'MA5' });
    ma5.setData(series.filter((p) => p.ma5 != null).map((p) => ({ time: p.date, value: p.ma5! })));

    const ma20 = priceChart.addSeries(LineSeries, { color: pal.ma20, lineWidth: 2, title: 'MA20' });
    ma20.setData(series.filter((p) => p.ma20 != null).map((p) => ({ time: p.date, value: p.ma20! })));

    const ma50 = priceChart.addSeries(LineSeries, { color: pal.ma50, lineWidth: 2, title: 'MA50' });
    ma50.setData(series.filter((p) => p.ma50 != null).map((p) => ({ time: p.date, value: p.ma50! })));

    priceChart.timeScale().fitContent();

    rsiChart = createChart(rsiEl, {
      ...baseOpts,
      width: rsiEl.clientWidth || 340,
      height: isMobile ? 120 : 140
    });
    const rsiLine = rsiChart.addSeries(LineSeries, { color: pal.rsi, lineWidth: 2, title: 'RSI(14)' });
    rsiLine.setData(series.filter((p) => p.rsi14 != null).map((p) => ({ time: p.date, value: p.rsi14! })));
    rsiLine.createPriceLine({ price: 60, color: pal.up, lineWidth: 1, lineStyle: 2, title: '60' });
    rsiLine.createPriceLine({ price: 45, color: pal.up, lineWidth: 1, lineStyle: 2, title: '45' });
    rsiLine.createPriceLine({ price: 70, color: pal.down, lineWidth: 1, lineStyle: 2, title: '70' });
    rsiChart.timeScale().fitContent();

    ro = new ResizeObserver(() => {
      if (priceEl && priceChart) priceChart.applyOptions({ width: priceEl.clientWidth });
      if (rsiEl && rsiChart) rsiChart.applyOptions({ width: rsiEl.clientWidth });
    });
    ro.observe(priceEl);
  }

  function cleanup() {
    ro?.disconnect();
    ro = null;
    priceChart?.remove();
    priceChart = null;
    rsiChart?.remove();
    rsiChart = null;
  }

  onMount(renderCharts);
  $effect(() => {
    // Re-render when series, S/R levels, or theme change
    void series;
    void support20;
    void resistance20;
    void theme;
    renderCharts();
  });
  onDestroy(cleanup);
</script>

{#if series.length === 0}
  <p class="muted">No persisted daily OHLCV bars available for charting.</p>
{:else}
  <div class="chart-legend">
    <span><i class="dot" style="background:{getChartPalette(theme).ma5}"></i>MA5</span>
    <span><i class="dot" style="background:{getChartPalette(theme).ma20}"></i>MA20</span>
    <span><i class="dot" style="background:{getChartPalette(theme).ma50}"></i>MA50</span>
    <span><i class="dot" style="background:{getChartPalette(theme).rsi}"></i>RSI(14) · Ideal Zone 45-60</span>
  </div>
  <div class="chart-box" bind:this={priceEl}></div>
  <div class="chart-box rsi-box" bind:this={rsiEl}></div>
{/if}
