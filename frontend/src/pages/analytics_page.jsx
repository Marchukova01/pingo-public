import { useEffect, useMemo, useState } from 'react';
import { excludePayment, getAnalytics, restorePayment } from '../api/analytics';
import { extractError } from '../api/client';
import { formatDate, formatMoney, todayStr } from '../utils/format';

const COLORS = ['#2563eb', '#8b5cf6', '#14b8a6', '#f59e0b', '#ef4444', '#ec4899', '#06b6d4', '#64748b'];

function datesFor(mode, customFrom, customTo) {
  if (mode === 'custom') return [customFrom, customTo];
  const today = todayStr();
  if (mode === 'year') return [`${today.slice(0, 4)}-01-01`, `${today.slice(0, 4)}-12-31`];
  const [year, month] = today.split('-').map(Number);
  const lastDay = new Date(year, month, 0).getDate();
  return [`${today.slice(0, 7)}-01`, `${today.slice(0, 7)}-${String(lastDay).padStart(2, '0')}`];
}

function categoryTotals(events, status) {
  const totals = new Map();
  for (const event of events) {
    if (event.status === status) totals.set(event.category, (totals.get(event.category) || 0) + event.amount);
  }
  return [...totals].sort((a, b) => b[1] - a[1]);
}

function CategoryChart({ title, events, status }) {
  const categories = categoryTotals(events, status);
  const total = categories.reduce((sum, [, amount]) => sum + amount, 0);
  let position = 0;
  const segments = categories.map(([, amount], index) => {
    const start = position;
    position += (amount / total) * 100;
    return `${COLORS[index % COLORS.length]} ${start}% ${position}%`;
  });
  return (
    <div className="panel analytics-chart">
      <h2>{title}</h2>
      {total === 0 ? <p className="muted">За этот период данных нет.</p> : (
        <div className="analytics-chart-body">
          <div className="donut" role="img" aria-label={`${title}: ${categories.map(([name, amount]) => `${name} ${formatMoney(amount)}`).join(', ')}`}
            style={{ background: `conic-gradient(${segments.join(', ')})` }}>
            <div className="donut-center"><strong>{formatMoney(total)}</strong><span>всего</span></div>
          </div>
          <ul className="analytics-legend">
            {categories.map(([name, amount], index) => (
              <li key={name}><span className="legend-dot" style={{ background: COLORS[index % COLORS.length] }} />
                <span>{name}</span><strong>{formatMoney(amount)}</strong></li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}

function MonthlyTrend({ events }) {
  const months = new Map();
  for (const event of events) {
    if (event.status === 'excluded') continue;
    const key = event.scheduledOn.slice(0, 7);
    const item = months.get(key) || { assumed: 0, planned: 0 };
    item[event.status] += event.amount;
    months.set(key, item);
  }
  const entries = [...months].sort(([a], [b]) => a.localeCompare(b));
  const maximum = Math.max(1, ...entries.map(([, value]) => value.assumed + value.planned));
  return (
    <div className="panel">
      <h2>Динамика по месяцам</h2>
      {entries.length === 0 ? <p className="muted">В выбранном периоде нет списаний.</p> : (
        <div className="trend-list">
          {entries.map(([key, value]) => (
            <div className="trend-row" key={key}>
              <span>{new Date(`${key}-01T12:00:00`).toLocaleDateString('ru-RU', { month: 'short', year: 'numeric' })}</span>
              <div className="trend-track" aria-label={`${key}: учтено ${formatMoney(value.assumed)}, план ${formatMoney(value.planned)}`}>
                <span className="trend-assumed" style={{ width: `${value.assumed / maximum * 100}%` }} />
                <span className="trend-planned" style={{ width: `${value.planned / maximum * 100}%` }} />
              </div>
              <strong>{formatMoney(value.assumed + value.planned)}</strong>
            </div>
          ))}
        </div>
      )}
      <p className="hint">Синий — прошедшие предполагаемые списания; бирюзовый — будущий план.</p>
    </div>
  );
}

export default function AnalyticsPage() {
  const today = todayStr();
  const [mode, setMode] = useState('month');
  const [customFrom, setCustomFrom] = useState(`${today.slice(0, 7)}-01`);
  const [customTo, setCustomTo] = useState(today);
  const [from, to] = useMemo(() => datesFor(mode, customFrom, customTo), [mode, customFrom, customTo]);
  const invalidRange = !from || !to || from > to;
  const [data, setData] = useState(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState('');
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    if (invalidRange) { setData(null); setLoading(false); return; }
    let active = true;
    setLoading(true);
    setError('');
    getAnalytics(from, to).then((response) => {
      if (active) setData(response);
    }).catch((err) => {
      if (active) { setData(null); setError(extractError(err)); }
    }).finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [from, to, invalidRange, reloadKey]);

  const changeExclusion = async (event) => {
    const key = `${event.subscriptionId}/${event.scheduledOn}`;
    setBusy(key);
    setError('');
    try {
      if (event.status === 'excluded') await restorePayment(event.subscriptionId, event.scheduledOn);
      else await excludePayment(event.subscriptionId, event.scheduledOn);
      setReloadKey((value) => value + 1);
    } catch (err) {
      setError(extractError(err));
    } finally { setBusy(''); }
  };

  const events = data?.events || [];
  return (
    <section className="analytics-page">
      <div className="page-head"><div><h1>Аналитика подписок</h1><p className="muted">Расходы по расписанию ваших подписок</p></div></div>
      <div className="panel analytics-filter">
        <div className="toolbar-inline" role="group" aria-label="Период аналитики">
          {[['month', 'Этот месяц'], ['year', 'Этот год'], ['custom', 'Свой период']].map(([value, label]) =>
            <button type="button" key={value} className={`btn ${mode === value ? 'btn-primary' : ''}`} onClick={() => setMode(value)} aria-pressed={mode === value}>{label}</button>)}
        </div>
        {mode === 'custom' && <div className="analytics-dates">
          <label>С <input type="date" value={customFrom} onChange={(event) => setCustomFrom(event.target.value)} /></label>
          <label>По <input type="date" value={customTo} onChange={(event) => setCustomTo(event.target.value)} /></label>
        </div>}
        {invalidRange && <p className="alert alert-error">Укажите корректный период: дата начала не позже даты конца.</p>}
      </div>
      <div className="alert alert-warn analytics-disclaimer">Прошедшие платежи считаются совершёнными по расписанию подписки. Pingo не проверяет списания в банке. Если платежа не было, исключите его в списке ниже. Для подписок без автоплатежа повторные списания появятся после выбора даты «Продлил до».</div>
      {error && <div className="alert alert-error" role="alert">{error}</div>}
      {loading ? <div className="loader">Загрузка аналитики…</div> : data && <>
        <div className="stats">
          <div className="stat"><div className="stat-label">Учтено как потраченное</div><div className="stat-value">{formatMoney(data.assumedSpent)}</div><p className="hint">Прошедшие даты, за вычетом исключений</p></div>
          <div className="stat"><div className="stat-label">Планируется</div><div className="stat-value">{formatMoney(data.planned)}</div><p className="hint">Будущие даты по сохранённому расписанию</p></div>
        </div>
        <div className="analytics-charts">
          <CategoryChart title="Потрачено по категориям" events={events} status="assumed" />
          <CategoryChart title="План по категориям" events={events} status="planned" />
        </div>
        <p className="hint">Категория определяется автоматически по названию сервиса. Незнакомые сервисы попадают в «Другое».</p>
        <MonthlyTrend events={events} />
        <div className="panel">
          <h2>История и план списаний</h2>
          {events.length === 0 ? <p className="muted">В этом периоде списаний нет.</p> : <>
            {events.length > 100 && <p className="hint">Показаны последние 100 из {events.length} дат. Суммы и графики учитывают весь период.</p>}
            <div className="payment-list">
              {events.slice(0, 100).map((event) => {
                const key = `${event.subscriptionId}/${event.scheduledOn}`;
                return <div className="payment-row" key={key}>
                  <div><strong>{event.subscriptionName}</strong><div className="muted small">{formatDate(event.scheduledOn)} · {event.category}</div></div>
                  <strong className={event.status === 'excluded' ? 'payment-excluded' : ''}>{formatMoney(event.amount, event.currency)}</strong>
                  <span className="payment-status">{event.status === 'planned' ? 'План' : event.status === 'excluded' ? 'Не было' : 'Учтено'}</span>
                  {event.status !== 'planned' && <button className="btn btn-small" type="button" disabled={busy === key || loading} onClick={() => changeExclusion(event)}>
                    {event.status === 'excluded' ? 'Вернуть в расчёт' : 'Списания не было — исключить'}
                  </button>}
                </div>;
              })}
            </div>
          </>}
        </div>
      </>}
    </section>
  );
}
