export type ThemeMode = 'dark' | 'light';
export type ThemePreference = 'auto' | 'dark' | 'light';

const STORAGE_KEY = 'idx-swing-theme';

export function getSystemTheme(): ThemeMode {
  if (typeof window !== 'undefined' && window.matchMedia && window.matchMedia('(prefers-color-scheme: light)').matches) {
    return 'light';
  }
  return 'dark';
}

export function getThemePreference(): ThemePreference {
  if (typeof window === 'undefined') return 'auto';
  try {
    const saved = window.localStorage.getItem(STORAGE_KEY);
    if (saved === 'light' || saved === 'dark' || saved === 'auto') return saved;
  } catch {
    // ignore storage errors
  }
  return 'auto';
}

export function resolveTheme(pref: ThemePreference): ThemeMode {
  return pref === 'auto' ? getSystemTheme() : pref;
}

export function getInitialTheme(): ThemeMode {
  if (typeof document !== 'undefined') {
    const attr = document.documentElement.getAttribute('data-theme');
    if (attr === 'light' || attr === 'dark') return attr;
  }
  return resolveTheme(getThemePreference());
}

export function applyThemePreference(pref: ThemePreference): ThemeMode {
  const resolved = resolveTheme(pref);
  if (typeof document !== 'undefined') {
    document.documentElement.setAttribute('data-theme', resolved);
    const meta = document.querySelector('meta[name="theme-color"]');
    if (meta) meta.setAttribute('content', resolved === 'light' ? '#f4f6fa' : '#0b1220');
  }
  try {
    window.localStorage.setItem(STORAGE_KEY, pref);
  } catch {
    // ignore storage errors
  }
  return resolved;
}

export function applyTheme(theme: ThemeMode): void {
  applyThemePreference(theme);
}

export function getChartPalette(theme: ThemeMode) {
  if (theme === 'light') {
    return {
      bg: '#ffffff',
      text: '#334155',
      grid: '#e2e8f0',
      border: '#cbd5e1',
      areaLine: '#0284c7',
      areaTop: 'rgba(2, 132, 199, 0.22)',
      areaBottom: 'rgba(2, 132, 199, 0.02)',
      up: '#059669',
      down: '#dc2626',
      volUp: 'rgba(5, 150, 105, 0.28)',
      volDown: 'rgba(220, 38, 38, 0.28)',
      ma5: '#2563eb',
      ma20: '#d97706',
      ma50: '#7c3aed',
      rsi: '#0284c7',
      sup: '#0284c7',
      res: '#d97706'
    };
  }
  return {
    bg: '#0e1726',
    text: '#94a3b8',
    grid: '#1b2940',
    border: '#263449',
    areaLine: '#38bdf8',
    areaTop: 'rgba(56, 189, 248, 0.28)',
    areaBottom: 'rgba(56, 189, 248, 0.02)',
    up: '#10b981',
    down: '#ef4444',
    volUp: 'rgba(16, 185, 129, 0.32)',
    volDown: 'rgba(239, 68, 68, 0.32)',
    ma5: '#60a5fa',
    ma20: '#fbbf24',
    ma50: '#c084fc',
    rsi: '#38bdf8',
    sup: '#38bdf8',
    res: '#f59e0b'
  };
}
