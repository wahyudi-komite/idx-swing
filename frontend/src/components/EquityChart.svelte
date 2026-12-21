<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { AreaSeries, ColorType, createChart, type IChartApi } from 'lightweight-charts';
  import type { EquityPoint } from '../lib/types';
  import { getChartPalette, type ThemeMode } from '../lib/theme';

  interface Props {
    points: EquityPoint[];
    theme?: ThemeMode;
  }

  let { points, theme = 'dark' }: Props = $props();
  let container: HTMLDivElement | undefined = $state();
  let chart: IChartApi | null = null;
  let ro: ResizeObserver | null = null;

  function render() {
    cleanup();
    if (!container || points.length === 0) return;

    const isMobile = typeof window !== 'undefined' && window.innerWidth <= 680;
    const pal = getChartPalette(theme);
    chart = createChart(container, {
      width: container.clientWidth || 340,
      height: isMobile ? 190 : 240,
      layout: {
        background: { type: ColorType.Solid, color: pal.bg },
        textColor: pal.text
      },
      grid: {
        vertLines: { color: pal.grid },
        horzLines: { color: pal.grid }
      },
      rightPriceScale: { borderColor: pal.border },
      timeScale: { borderColor: pal.border }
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
      lineColor: pal.areaLine,
      topColor: pal.areaTop,
      bottomColor: pal.areaBottom,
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
    void theme;
    render();
  });
  onDestroy(cleanup);
</script>

{#if points.length === 0}
  <p class="muted">No completed trades to plot an equity curve.</p>
{:else}
  <div class="chart-box" bind:this={container}></div>
{/if}
