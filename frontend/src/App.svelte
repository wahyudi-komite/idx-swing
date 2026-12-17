<script lang="ts">
  import { onMount } from 'svelte';
  import DashboardView from './views/DashboardView.svelte';
  import ScannerView from './views/ScannerView.svelte';
  import CandidateView from './views/CandidateView.svelte';
  import BacktestView from './views/BacktestView.svelte';
  import DataHealthView from './views/DataHealthView.svelte';
  import SettingsView from './views/SettingsView.svelte';
  import type { SystemHealth } from './lib/types';
  import { badgeClass } from './lib/format';

  type TabId = 'dashboard' | 'scanner' | 'candidate' | 'backtest' | 'data-health' | 'settings';

  const navItems: Array<{ id: TabId; label: string }> = [
    { id: 'dashboard', label: 'Dashboard' },
    { id: 'scanner', label: 'Daily Scanner' },
    { id: 'candidate', label: 'Candidate Detail' },
    { id: 'backtest', label: 'Backtest' },
    { id: 'data-health', label: 'Data Health' },
    { id: 'settings', label: 'Settings' }
  ];

  let activeTab: TabId = $state('dashboard');
  let selectedSymbol = $state('');
  let sysHealth: SystemHealth | null = $state(null);

  function openSymbol(sym: string) {
    selectedSymbol = sym;
    activeTab = 'candidate';
  }

  function navigate(tab: string) {
    if (navItems.some((n) => n.id === tab)) {
      activeTab = tab as TabId;
    }
  }

  onMount(async () => {
    try {
      const res = await fetch('/api/health');
      if ((res.headers.get('content-type') || '').includes('application/json')) {
        sysHealth = await res.json();
      }
    } catch {
      sysHealth = null;
    }
  });
</script>

<svelte:head>
  <title>IDX Penny Stock Swing Scanner</title>
</svelte:head>

<div class="shell">
  <header class="app-header">
    <div class="brand">
      <p class="eyebrow">IDX / BEI · EARLY ACCUMULATION RESEARCH</p>
      <h1>IDX Swing Scanner</h1>
    </div>
    <div class="header-meta">
      <span class={badgeClass(sysHealth?.status ?? 'unavailable')}>
        API: {sysHealth?.status ?? 'offline'}
      </span>
      <span class={badgeClass(sysHealth?.database ?? 'unavailable')}>
        DB: {sysHealth?.database ?? 'offline'}
      </span>
      <span class="pill">v{sysHealth?.version ?? '1.0.0'}</span>
    </div>
  </header>

  <nav class="tabs" aria-label="Main navigation">
    {#each navItems as item}
      <button
        class="tab-btn"
        class:active={activeTab === item.id}
        onclick={() => (activeTab = item.id)}
      >
        {item.label}
      </button>
    {/each}
  </nav>

  <main class="content">
    {#if activeTab === 'dashboard'}
      <DashboardView onSelectSymbol={openSymbol} onNavigate={navigate} />
    {:else if activeTab === 'scanner'}
      <ScannerView onSelectSymbol={openSymbol} />
    {:else if activeTab === 'candidate'}
      <CandidateView symbol={selectedSymbol} />
    {:else if activeTab === 'backtest'}
      <BacktestView />
    {:else if activeTab === 'data-health'}
      <DataHealthView />
    {:else if activeTab === 'settings'}
      <SettingsView />
    {/if}
  </main>

  <footer class="foot">
    <span>Research &amp; decision-support tool for IDX Rp50–250 equities — not automated trading, investment advice, or a return guarantee.</span>
    <span>Timezone: Asia/Jakarta</span>
  </footer>
</div>
