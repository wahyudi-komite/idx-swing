<script lang="ts">
  import { onMount } from 'svelte';

  type Health = { status: string; database: string };
  let health: Health | null = $state(null);
  let error = $state('');

  onMount(async () => {
    try {
      const response = await fetch('/api/health');
      if (!response.ok) throw new Error(`API returned ${response.status}`);
      health = await response.json();
    } catch (e) {
      error = e instanceof Error ? e.message : 'Unable to reach API';
    }
  });
</script>

<svelte:head>
  <title>IDX Penny Stock Swing Scanner</title>
</svelte:head>

<main>
  <header>
    <div>
      <p class="eyebrow">MARKET DATA FOUNDATION</p>
      <h1>IDX Penny Stock Scanner</h1>
      <p class="muted">Early Accumulation · Daily Swing Scanner</p>
    </div>
    <span class="pill">Phase 1</span>
  </header>

  <section class="panel">
    <h2>System health</h2>
    {#if health}
      <p>API status: <strong>{health.status}</strong></p>
      <p>Database: <strong>{health.database}</strong></p>
    {:else if error}
      <p class="error">{error}</p>
    {:else}
      <p class="muted">Checking backend connection…</p>
    {/if}
  </section>

  <section class="grid">
    <article class="panel">
      <p class="eyebrow">INSTRUMENT MASTER</p>
      <h3>IDX listed equities</h3>
      <p class="muted">Instrument synchronization status will be shown here.</p>
    </article>
    <article class="panel">
      <p class="eyebrow">DAILY OHLCV</p>
      <h3>Market data ingestion</h3>
      <p class="muted">Provider health and last successful sync will be shown here.</p>
    </article>
  </section>
</main>
