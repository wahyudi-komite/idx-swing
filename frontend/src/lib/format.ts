export function formatTimestamp(iso: string | null | undefined): string {
  if (!iso) return 'Never';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return (
    d.toLocaleString('id-ID', {
      timeZone: 'Asia/Jakarta',
      year: 'numeric',
      month: 'short',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    }) + ' WIB'
  );
}

export function formatNumber(n: number | null | undefined): string {
  if (n === null || n === undefined || Number.isNaN(n)) return '0';
  return new Intl.NumberFormat('id-ID').format(n);
}

export function formatIDR(raw: string | number | null | undefined): string {
  if (raw === null || raw === undefined || raw === '') return '-';
  const num = typeof raw === 'number' ? raw : Number(raw);
  if (Number.isNaN(num)) return String(raw);
  if (Math.abs(num) >= 1_000_000_000) {
    return `Rp${(num / 1_000_000_000).toFixed(2)}B`;
  }
  if (Math.abs(num) >= 1_000_000) {
    return `Rp${(num / 1_000_000).toFixed(1)}M`;
  }
  return `Rp${new Intl.NumberFormat('id-ID', { maximumFractionDigits: 2 }).format(num)}`;
}

export function formatPct(n: number | null | undefined, signed = false): string {
  if (n === null || n === undefined || Number.isNaN(n)) return '-';
  const prefix = signed && n > 0 ? '+' : '';
  return `${prefix}${n.toFixed(2)}%`;
}

export function badgeClass(status: string | undefined): string {
  switch ((status ?? '').toLowerCase()) {
    case 'ok':
    case 'connected':
    case 'healthy':
    case 'success':
    case 'completed':
    case 'ready':
    case 'strong':
    case 'tp1_reached':
    case 'tp2_reached':
    case 'sent':
      return 'badge badge-ok';
    case 'degraded':
    case 'partial':
    case 'running':
    case 'warning':
    case 'qualifying':
    case 'entry_pending':
    case 'active_evaluation':
      return 'badge badge-warn';
    case 'failing':
    case 'failed':
    case 'unavailable':
    case 'blocked':
    case 'rejected':
    case 'stop_loss_reached':
    case 'stop_loss':
    case 'gap_stop_loss':
      return 'badge badge-err';
    default:
      return 'badge badge-neutral';
  }
}
