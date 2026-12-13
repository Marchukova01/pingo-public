import { useState } from 'react';

export default function ThemeToggle() {
  const [theme, setTheme] = useState(() => document.documentElement.dataset.theme || 'light');
  const nextTheme = theme === 'dark' ? 'light' : 'dark';
  const label = nextTheme === 'dark' ? 'Тёмная тема' : 'Светлая тема';

  const toggleTheme = () => {
    document.documentElement.dataset.theme = nextTheme;
    setTheme(nextTheme);
    try {
      localStorage.setItem('pingo-theme', nextTheme);
    } catch (_) {
      // The switch still works for this page when browser storage is unavailable.
    }
  };

  return (
    <button className="theme-toggle" type="button" onClick={toggleTheme}
      aria-label={`Включить ${label.toLowerCase()}`} aria-pressed={theme === 'dark'} title={`Включить ${label.toLowerCase()}`}>
      <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
        <path d="M12 3a5 5 0 0 0-3.2 8.8c.8.7 1.2 1.5 1.2 2.5V16h4v-1.7c0-1 .4-1.8 1.2-2.5A5 5 0 0 0 12 3Z" />
        <path d="M10 19h4m-3 2h2" />
      </svg>
      <span>{label}</span>
    </button>
  );
}
