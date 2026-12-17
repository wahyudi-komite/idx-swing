<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { AreaSeries, ColorType, createChart, type IChartApi } from 'lightweight-charts';
  import type { EquityPoint } from '../lib/types';

  interface Props {
    points: EquityPoint[];
  }

  let { points }: Props = $props();
  let container: HTMLDivElement | undefined = $state();
  let chart: IChartApi | null = null;
  let ro: ResizeObserver | null = null;

  function render() {
    cleanup();
    if (!container || points.length === 0) return;

    chart = createChart(container, {
      width: container.clientWidth || 640,
      height: 240,
      layout: {
        background: { type: ColorType.Solid, color: '#0e1726' },
        textColor: '#94a3b8'
      },
      grid: {
        vertLines: { color: '#1b2940' },
        horzLines: { color: '#1b2940' }
      },
      rightPriceScale: { borderColor: '#263449' },
      timeScale: { borderColor: '#263449' }
    });

    // Deduplicate same exit date keeping latest equity point for Lightweight Charts monotonicity
    const byDate = new Map<string, number>();
    for (const p of points) {
      byDate.set(p.date, p.equity);
    }
    const cleanData = Array.from(byDate.entries())
      .sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0))
      .map(([time, value]) => ({ time, value }));

    const area = chart.addSeries(AreaSeries, {
      lineColor: '#38bdf8',
      topColor: 'rgba(56, 189, 248, 0.32)',
      bottomColor: 'rgba(56, 189, 248, 0.02)',
      lineWidth: 2
    });
    area.setData(cleanData);
    chart.timeScale().fitContent();

    ro = new ResizeObserver(() => {
      if (container && chart) chart.applyOptions({ width: container.clientWidth });
    });
    ro.observe(container);
  }

  function cleanup() {
    ro?.disconnect();
    ro = null;
    chart?.remove();
    chart = null;
  }

  onMount(render);
  $effect(() => {
    void points;
    render();
  });
  onDestroy(cleanup);
</script>

{#if points.length === 0}
  <p class="muted">No completed trades to plot an equity curve.</p>
{:else}
  <div class="chart-box" bind:this={container}></div>
{/if}
