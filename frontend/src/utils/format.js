export const CURRENCY = 'RUB'; // дефолт, пока валюта одна — но она параметр

// Пока только RUB — добавьте USD/EUR, когда бэкенд поддержит
export const CURRENCY_OPTIONS = [
  { value: 'RUB', label: '₽ RUB' },
  // { value: 'USD', label: '$ USD' },
  // { value: 'EUR', label: '€ EUR' },
];

export const UNITS_OPTIONS = [
  { value: 'days', label: 'дн.' },
  { value: 'months', label: 'мес.' },
  { value: 'years', label: 'г.' },
];

const UNIT_FORMS = {
  days: ['день', 'дня', 'дней'],
  months: ['месяц', 'месяца', 'месяцев'],
  years: ['год', 'года', 'лет'],
};

function pluralize(n, forms) {
  const n10 = n % 10;
  const n100 = n % 100;
  if (n10 === 1 && n100 !== 11) return forms[0];
  if (n10 >= 2 && n10 <= 4 && (n100 < 10 || n100 >= 20)) return forms[1];
  return forms[2];
}

/** Минорные единицы (копейки) → в более крупные с учётом валюты. */
export function formatMoney(minorUnits, currency = CURRENCY) {
  if (minorUnits === null || minorUnits === undefined || minorUnits === '') return '—';
  const amount = Number(minorUnits) / 100;
  if (Number.isNaN(amount)) return '—';
  try {
    return new Intl.NumberFormat('ru-RU', { style: 'currency', currency }).format(amount);
  } catch {
    return `${amount.toFixed(2)} ${currency}`;
  }
}

/** Ввод в основных единицах (руб.) → минорные (коп.). Пусто → null. */
export function toMinorUnits(input) {
  if (input === '' || input == null) return null;
  const n = Number(String(input).replace(',', '.'));
  if (Number.isNaN(n)) return null;
  return Math.round(n * 100);
}

/** Минорные → "300.00" для value в input. */
export function fromMinorUnits(minorUnits) {
  if (minorUnits == null) return '';
  return (Number(minorUnits) / 100).toFixed(2);
}

export function formatDate(iso, mode = 'short') {
  if (!iso) return '—';
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(iso);
  const d = m ? new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3])) : new Date(iso);
  if (Number.isNaN(d.getTime())) return '—';
  if (mode === 'long') return d.toLocaleDateString('ru-RU', { day: '2-digit', month: 'long', year: 'numeric' });
  return d.toLocaleDateString('ru-RU', { day: '2-digit', month: '2-digit', year: 'numeric' });
}

export function formatDateLong(iso) {
  if (!iso) return '—';
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(String(iso));
  if (!m) return '—';
  const d = new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
  return d.toLocaleDateString('ru-RU', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  });
}

export function formatPeriod(period) {
  // if (period === null) return 'бессрочно';
  if (!period) return '—';
  const count = Number(period.count) || 1;
  const forms = UNIT_FORMS[period.units] || [period.units, period.units, period.units];
  return `${count} ${pluralize(count, forms)}`;
}

export function todayStr() {
  const d = new Date();
  return [
    d.getFullYear(),
    String(d.getMonth() + 1).padStart(2, '0'),
    String(d.getDate()).padStart(2, '0'),
  ].join('-');
}

// Бессрочная подписка?
export function isPerpetualSub(sub) {
  if (!sub) return false;
  return (
    sub?.subAutopayment === true
    // sub?.subPeriod === null ||
    // sub?.subEndDate === null 
  );
}
export function formatSubEndDate(sub, mode = 'short') {
  if (isPerpetualSub(sub)) return '∞';
  return formatDate(sub?.subEndDate, mode);
}