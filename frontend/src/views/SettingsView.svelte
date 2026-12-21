<script lang="ts">
  import { onMount } from 'svelte';
  import type { SettingsPayload } from '../lib/types';
  import { badgeClass, formatTimestamp } from '../lib/format';

  let settings: SettingsPayload | null = $state(null);
  let loading = $state(true);
  let err = $state('');

  async function load() {
    loading = true;
    err = '';
    try {
      const res = await fetch('/api/v1/settings');
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      settings = await res.json();
    } catch (e) {
      err = e instanceof Error ? e.message : 'Unable to load settings';
    } finally {
      loading = false;
    }
  }

  onMount(load);
</script>

<div class="view-head">
  <div>
    <p class="eyebrow">CONFIGURATION &amp; SECURITY</p>
    <h2>Strategy Version, Integrations &amp; Notifications</h2>
  </div>
  <button type="button" class="btn" onclick={load} disabled={loading}>Refresh</button>
</div>

{#if err}<section class="panel alert-err"><p>{err}</p></section>{/if}

{#if settings}
  <section class="grid-2">
    <article class="panel">
      <p class="eyebrow">ACTIVE STRATEGY CONFIGURATION</p>
      <h3>Versioned Screening Rules (ID #{settings.strategy_config_id || 'default'})</h3>
      <div class="kv-grid">
        <div><span class="label">Version</span><strong>{String(settings.strategy.version_name ?? 'v1.0.0')}</strong></div>
        <div><span class="label">Price Universe</span><strong>Rp{String(settings.strategy.min_price)} – Rp{String(settings.strategy.max_price)}</strong></div>
        <div><span class="label">Min Active Sessions</span><strong>{String(settings.strategy.min_active_sessions_20)} / {String(settings.strategy.expected_window_sessions)}</strong></div>
        <div><span class="label">Min Median Value (20d)</span><strong>Rp{String(settings.strategy.min_median_value_traded_20)}</strong></div>
        <div><span class="label">Qualify / Strong Score</span><strong>{String(settings.strategy.min_qualify_score)} / {String(settings.strategy.strong_score_cutoff)}</strong></div>
        <div><span class="label">Max Daily Picks</span><strong>{String(settings.strategy.max_daily_candidates)}</strong></div>
        <div><span class="label">Weights (T/A/M/B/L)</span><strong>{String(settings.strategy.weight_trend)}/{String(settings.strategy.weight_accumulation)}/{String(settings.strategy.weight_momentum)}/{String(settings.strategy.weight_breakout)}/{String(settings.strategy.weight_liquidity)}</strong></div>
        <div><span class="label">SL / TP1 / TP2 / Hold</span><strong>-{String(settings.strategy.stop_loss_pct)}% / +{String(settings.strategy.tp1_pct)}% / +{String(settings.strategy.tp2_pct)}% / {String(settings.strategy.max_hold_sessions)}d</strong></div>
      </div>
    </article>

    <article class="panel">
      <p class="eyebrow">SERVER-SIDE SECRETS &amp; SCHEDULE</p>
      <h3>Integration Status (Keys Never Exposed to Browser)</h3>
      <div class="kv-grid">
        <div><span class="label">Primary Provider</span><strong>{settings.primary_provider}</strong></div>
        <div><span class="label">Fallback Provider</span><strong>{settings.fallback_provider}</strong></div>
        <div><span class="label">DataCedar API Key</span><span class={badgeClass(settings.datacedar_key_set ? 'ok' : 'warning')}>{settings.datacedar_key_set ? 'configured' : 'missing'}</span></div>
        <div><span class="label">API.co.id API Key</span><span class={badgeClass(settings.apicoid_key_set ? 'ok' : 'warning')}>{settings.apicoid_key_set ? 'configured' : 'missing'}</span></div>
        <div><span class="label">Telegram Bot Alerts</span><span class={badgeClass(settings.telegram_enabled ? 'ok' : 'warning')}>{settings.telegram_enabled ? 'enabled' : 'disabled'}</span></div>
        <div><span class="label">Admin Token Guard</span><span class={badgeClass(settings.admin_auth_enabled ? 'ok' : 'warning')}>{settings.admin_auth_enabled ? 'active' : 'dev-open'}</span></div>
        <div><span class="label">Timezone</span><strong>{settings.timezone}</strong></div>
        <div><span class="label">Sync Schedule</span><strong>{settings.sync_schedule}</strong></div>
      </div>
    </article>
  </section>

  <section class="panel">
    <p class="eyebrow">TELEGRAM NOTIFICATION AUDIT</p>
    <h3>Recent Deduplicated Notifications</h3>
    <div class="table-wrap">
      <table class="m-cards">
        <thead><tr><th>ID</th><th>Type</th><th>Dedup Key</th><th>Status</th><th>Sent At</th><th>Error</th></tr></thead>
        <tbody>
          {#if settings.recent_notifications.length === 0}
            <tr><td colspan="6" class="muted">No notifications sent yet.</td></tr>
          {:else}
            {#each settings.recent_notifications as n}
              <tr>
                <td data-label="ID">#{n.id}</td>
                <td data-label="Type">{n.notification_type}</td>
                <td data-label="Dedup Key"><code>{n.dedup_key}</code></td>
                <td data-label="Status"><span class={badgeClass(n.status)}>{n.status}</span></td>
                <td data-label="Sent At">{formatTimestamp(n.sent_at)}</td>
                <td data-label="Error" class="err-text">{n.error_message || '-'}</td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
  </section>
{/if}
