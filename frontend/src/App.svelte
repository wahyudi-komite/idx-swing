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
  import {
    applyThemePreference,
    getInitialTheme,
    getThemePreference,
    type ThemeMode,
    type ThemePreference
  } from './lib/theme';

  type TabId = 'dashboard' | 'scanner' | 'candidate' | 'backtest' | 'data-health' | 'settings';

  const navItems: Array<{ id: TabId; label: string; shortLabel: string }> = [
    { id: 'dashboard', label: 'Dashboard', shortLabel: 'Home' },
    { id: 'scanner', label: 'Daily Scanner', shortLabel: 'Scan' },
    { id: 'candidate', label: 'Candidate Detail', shortLabel: 'Chart' },
    { id: 'backtest', label: 'Backtest', shortLabel: 'Test' },
    { id: 'data-health', label: 'Data Health', shortLabel: 'Health' },
    { id: 'settings', label: 'Settings', shortLabel: 'Set' }
  ];

  let activeTab: TabId = $state('dashboard');
  let selectedSymbol = $state('');
  let sysHealth: SystemHealth | null = $state(null);
  let themePref: ThemePreference = $state(getThemePreference());
  let theme: ThemeMode = $state(getInitialTheme());

  const themeOrder: ThemePreference[] = ['auto', 'light', 'dark'];

  function toggleTheme() {
    const nextIdx = (themeOrder.indexOf(themePref) + 1) % themeOrder.length;
    themePref = themeOrder[nextIdx];
    theme = applyThemePreference(themePref);
  }

  function themeLabel(pref: ThemePreference): string {
    if (pref === 'auto') return 'Theme: Auto (system). Click for Light';
    if (pref === 'light') return 'Theme: Light. Click for Dark';
    return 'Theme: Dark. Click for Auto';
  }

  function openSymbol(sym: string) {
    selectedSymbol = sym;
    activeTab = 'candidate';
    if (typeof window !== 'undefined') window.scrollTo({ top: 0 });
  }

  function navigate(tab: string) {
    if (navItems.some((n) => n.id === tab)) {
      activeTab = tab as TabId;
      if (typeof window !== 'undefined') window.scrollTo({ top: 0 });
    }
  }

  onMount(() => {
    theme = applyThemePreference(themePref);

    const mq = window.matchMedia ? window.matchMedia('(prefers-color-scheme: light)') : null;
    const onSchemeChange = () => {
      if (themePref === 'auto') {
        theme = applyThemePreference('auto');
      }
    };
    mq?.addEventListener?.('change', onSchemeChange);

    (async () => {
      try {
        const res = await fetch('/api/health');
        if ((res.headers.get('content-type') || '').includes('application/json')) {
          sysHealth = await res.json();
        }
      } catch {
        sysHealth = null;
      }
    })();

    return () => {
      mq?.removeEventListener?.('change', onSchemeChange);
    };
  });
</script>

<svelte:head>
  <title>IDX Penny Stock Swing Scanner</title>
</svelte:head>

<div class="shell">
  <header class="app-header">
    <div class="brand">
      <p class="eyebrow desktop-only-inline">IDX / BEI · EARLY ACCUMULATION RESEARCH</p>
      <h1>IDX Swing Scanner</h1>
    </div>
    <div class="header-meta">
      <span class={badgeClass(sysHealth?.status ?? 'unavailable')}>
        API: {sysHealth?.status ?? 'offline'}
      </span>
      <span class="{badgeClass(sysHealth?.database ?? 'unavailable')} desktop-only-inline">
        DB: {sysHealth?.database ?? 'offline'}
      </span>
      <span class="pill desktop-only-inline">v{sysHealth?.version ?? '1.0.0'}</span>
      <button
        type="button"
        class="theme-toggle"
        onclick={toggleTheme}
        aria-label={themeLabel(themePref)}
        title={themeLabel(themePref)}
      >
        {#if themePref === 'auto'}
          <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <rect x="2" y="3" width="20" height="14" rx="2" ry="2" />
            <path d="M8 21h8M12 17v4" />
          </svg>
        {:else if themePref === 'light'}
          <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <circle cx="12" cy="12" r="4" />
            <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41" />
          </svg>
        {:else}
          <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" />
          </svg>
        {/if}
      </button>
    </div>
  </header>

  <nav class="tabs desktop-nav" aria-label="Main navigation">
    {#each navItems as item}
      <button
        type="button"
        class="tab-btn"
        class:active={activeTab === item.id}
        aria-current={activeTab === item.id ? 'page' : undefined}
        onclick={() => navigate(item.id)}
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
      <CandidateView symbol={selectedSymbol} {theme} />
    {:else if activeTab === 'backtest'}
      <BacktestView {theme} />
    {:else if activeTab === 'data-health'}
      <DataHealthView />
    {:else if activeTab === 'settings'}
      <SettingsView />
    {/if}
  </main>

  <footer class="foot">
    <span>Research and decision-support tool for IDX Rp50-250 equities. Not automated trading, investment advice, or a return guarantee.</span>
    <span>Timezone: Asia/Jakarta</span>
  </footer>
</div>

<nav class="bottom-nav" aria-label="Mobile navigation">
  {#each navItems as item}
    <button
      type="button"
      class="bottom-nav-btn"
      class:active={activeTab === item.id}
      aria-current={activeTab === item.id ? 'page' : undefined}
      onclick={() => navigate(item.id)}
    >
      <svg class="bnav-icon" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        {#if item.id === 'dashboard'}
          <path d="M3 10.5L12 3l9 7.5V20a1 1 0 0 1-1 1h-5.5v-6.5h-5V21H4a1 1 0 0 1-1-1z" />
        {:else if item.id === 'scanner'}
          <circle cx="11" cy="11" r="7" />
          <path d="M21 21l-4.35-4.35" />
        {:else if item.id === 'candidate'}
          <path d="M4 19V5" />
          <path d="M4 19h16" />
          <path d="M8 14l3-4 4 3 4-6" />
        {:else if item.id === 'backtest'}
          <path d="M3 12a9 9 0 1 0 3-6.7L3 8" />
          <path d="M3 3v5h5" />
          <path d="M12 7v5l3 2" />
        {:else if item.id === 'data-health'}
          <path d="M3 12h4l2.5-6 4 12 2.5-6H21" />
        {:else}
          <circle cx="12" cy="12" r="3" />
          <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33h.01a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82v.01a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" />
        {/if}
      </svg>
      <span>{item.shortLabel}</span>
    </button>
  {/each}
</nav>
