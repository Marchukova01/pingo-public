const STORAGE_KEY = 'pingo.subscriptionColors';

export const PRESET_COLORS = [
  '#ef4444', // red
  '#f97316', // orange
  '#eab308', // yellow
  '#6dad34', // lime green
  '#0eb51f', // green
  '#14b8a6', // teal
  '#0cb7eb', // light blue
  '#3b82f6', // blue
  '#8b5cf6', // violet
  '#ec4899', // pink
];

function hueForId(id) {
  const s = String(id || '');
  let hash = 0;

  for (let i = 0; i < s.length; i++) {
    hash = Math.imul(hash, 31) + s.charCodeAt(i);
    hash = hash | 0;
  }
  // MurmurHash3 finalizer
  hash ^= hash >>> 16;
  hash = Math.imul(hash, 0x85ebca6b);
  hash ^= hash >>> 13;
  hash = Math.imul(hash, 0xc2b2ae35);
  hash ^= hash >>> 16;

  return Math.abs(hash) % 360;
}

export function colorForId(id) {
  if (!id) return 'hsl(220, 10%, 70%)';
  return `hsl(${hueForId(id)}, 60%, 45%)`;
}

export function lightColorForId(id) {
  if (!id) return 'hsl(220, 10%, 85%)';
  return `hsl(${hueForId(id)}, 65%, 78%)`;
}

export function withOpacity(color, alpha = 0.2) {
  if (!color) return `rgba(0, 0, 0, ${alpha})`;
  if (color.startsWith('#')) {
    let hex = color.slice(1);
    if (hex.length === 3) hex = hex.split('').map((c) => c + c).join('');
    const r = parseInt(hex.slice(0, 2), 16);
    const g = parseInt(hex.slice(2, 4), 16);
    const b = parseInt(hex.slice(4, 6), 16);
    return `rgba(${r}, ${g}, ${b}, ${alpha})`;
  }
  if (color.startsWith('hsl(')) {
    return color.replace('hsl(', 'hsla(').replace(/\)$/, `, ${alpha})`);
  }
  if (color.startsWith('rgb(')) {
    return color.replace('rgb(', 'rgba(').replace(/\)$/, `, ${alpha})`);
  }
  return color;
}

export function loadColorOverrides() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    return raw ? JSON.parse(raw) : {};
  } catch {
    return {};
  }
}
export function saveColorOverride(id, color) {
  const all = loadColorOverrides();
  if (color) all[id] = color;
  else delete all[id];
  localStorage.setItem(STORAGE_KEY, JSON.stringify(all));
  return all;
}

export function toHexColor(color, fallback = '#3b82f6') {
    if (!color) return fallback;
    if (color.startsWith('#')) return color;

    const m = /^hsl\(\s*([\d.]+)\s*,\s*([\d.]+)%\s*,\s*([\d.]+)%\s*\)$/i.exec(color);
    if (!m) return fallback;

    const h = Number(m[1]);
    const s = Number(m[2]) / 100;
    const l = Number(m[3]) / 100;
    const k = (n) => (n + h / 30) % 12;
    const a = s * Math.min(l, 1 - l);
    const f = (n) => l - a * Math.max(-1, Math.min(k(n) - 3, Math.min(9 - k(n), 1)));
    const to = (x) => Math.round(x * 255).toString(16).padStart(2, '0');
    return `#${to(f(0))}${to(f(8))}${to(f(4))}`;
}