import { useEffect, useMemo, useState } from 'react';
import { Link, useLocation } from 'react-router-dom';
import * as subsApi from '../api/subscriptions';
import { extractError } from '../api/client';
import { toArray } from '../utils/normalize';
import { useCurrentUser } from '../context/current_user_context';
import {
  isPerpetualSub,
  formatMoney,
  formatDate,
  formatDateLong,
  formatPeriod
} from '../utils/format';
import {
    colorForId,
    // lightColorForId,
    withOpacity,
    toHexColor,
    PRESET_COLORS,
    loadColorOverrides,
    saveColorOverride,
} from '../utils/colors';

const MONTH_NAMES = [
  'Январь', 'Февраль', 'Март', 'Апрель', 'Май', 'Июнь',
  'Июль', 'Август', 'Сентябрь', 'Октябрь', 'Ноябрь', 'Декабрь',
];
const WEEKDAY_NAMES = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'];

const pad = (n) => String(n).padStart(2, '0');
const toKey = (y, m, d) => `${y}-${pad(m + 1)}-${pad(d)}`;

/** "YYYY-MM-DD" → Date local */
function parseISODate(str) {
    if (!str) return null;
    const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(String(str));
    if (!m) return null;
    return new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
}

function addPeriodToDate(date, period) {
    const d = new Date(date);
    const count = Number(period.count) || 1;
    switch (period.units) {
      case 'days':   d.setDate(d.getDate() + count); break;
      case 'months': d.setMonth(d.getMonth() + count); break;
      case 'years':  d.setFullYear(d.getFullYear() + count); break;
    }
    return d;
}

function paymentEventsInRange(sub, rangeStart, rangeEnd) {
    const events = [];
    const start = parseISODate(sub.subStartDate);
    if (!start) return events;

    const isAutopay = isPerpetualSub(sub);

    let period = null;
    period = sub.subPeriod;
    if (sub.subPeriod && sub.subPeriod.count && sub.subPeriod.units) {
      period = sub.subPeriod;
    } else if (isAutopay) {
        period = { count: 3, units: 'days' };
    }

    if (!period) {
        if (start >= rangeStart && start <= rangeEnd) {
          events.push({ date: start, type: 'start', isAutopay });
        }
        return events;
    }

    let current = new Date(start);
    let steps = 0;
    const MAX_STEPS = 5000;

    if (current < rangeStart) {
      if (period.units === 'days' || period.units === 'weeks') {
        const dayDiff = Math.floor((rangeStart - current) / 86400000);
        const stepDays = period.units === 'days' ? period.count : period.count * 7;
        const skip = Math.max(0, Math.floor(dayDiff / stepDays) - 1);
        if (skip > 0) current.setDate(current.getDate() + skip * stepDays);
      } else if (period.units === 'months') {
        const monthDiff =
          (rangeStart.getFullYear() - current.getFullYear()) * 12 +
          (rangeStart.getMonth() - current.getMonth());
        const skip = Math.max(0, Math.floor(monthDiff / period.count) - 1);
        if (skip > 0) current.setMonth(current.getMonth() + skip * period.count);
      } else if (period.units === 'years') {
        const yearDiff = rangeStart.getFullYear() - current.getFullYear();
        const skip = Math.max(0, Math.floor(yearDiff / period.count) - 1);
        if (skip > 0) current.setFullYear(current.getFullYear() + skip * period.count);
      }
    }

    while (current <= rangeEnd && steps < MAX_STEPS) {
      if (current >= rangeStart) {
        const isStart = current.getTime() === start.getTime();
        events.push({
          date: new Date(current),
          type: isStart ? 'start' : 'payment',
          isAutopay,
        });
      }
      current = addPeriodToDate(current, period);
      steps++;
    }
    return events;
}

function buildMonthGrid(year, month) {
    const first = new Date(year, month, 1);
    const offset = (first.getDay() + 6) % 7;
    const daysInMonth = new Date(year, month + 1, 0).getDate();
    const totalCells = Math.ceil((offset + daysInMonth) / 7) * 7;
    const start = new Date(year, month, 1 - offset);
    return Array.from({ length: totalCells }, (_, i) => {
      const d = new Date(start);
      d.setDate(start.getDate() + i);
      return {
        date: d,
        inMonth: d.getMonth() === month,
        key: toKey(d.getFullYear(), d.getMonth(), d.getDate()),
      };
    });
  }

  function compareSubNames(a, b) {
    return String(a?.subscription?.subName || '')
      .localeCompare(String(b?.subscription?.subName || ''), 'en');
  }

function CalendarEventDot({ color, letter }) {
    if (letter) {
        return (
        <span className="calendar-event-dot" style={{ background: color }}>
            <svg viewBox="0 0 12 12" width="100%" height="100%" aria-hidden="true">
            <text
                x="6"
                y="6"
                textAnchor="middle"
                dominantBaseline="central"
                fontFamily="system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif"
                fontSize="9"
                fontWeight="700"
                fill="#fff"
            >
                {letter}
            </text>
            </svg>
        </span>
        );
    }
    return <span className="calendar-event-dot" style={{ background: color }} />;
}

export default function CalendarPage() {
    const { user } = useCurrentUser();

    const [subs, setSubs] = useState([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');

    const today = new Date();
    const [year, setYear] = useState(today.getFullYear());
    const [month, setMonth] = useState(today.getMonth());

    const location = useLocation();
    const [selectedDay, setSelectedDay] = useState(
        () => location.state?.selectedDay ?? null
    );

    // marker color
    const [colorOverrides, setColorOverrides] = useState(loadColorOverrides);
    const [openPickerId, setOpenPickerId] = useState(null);

    const getColor = (id) => colorOverrides[id] || colorForId(id);

    const handleColorChange = (id, color) => {
        const next = saveColorOverride(id, color);
        setColorOverrides(next);
        setOpenPickerId(null);
    };

    useEffect(() => {
        if (!openPickerId) return;
        const onClick = (e) => {
        if (!e.target.closest('.color-picker') && !e.target.closest('.day-event-color-btn')) {
            setOpenPickerId(null);
        }
        };
        document.addEventListener('mousedown', onClick);
        return () => document.removeEventListener('mousedown', onClick);
    }, [openPickerId]);

    useEffect(() => {
      if (!user) return;
      let cancelled = false;
      setLoading(true);
      setError('');
      subsApi
        .listSubscriptions({ userId: user.id })
        .then((data) => { if (!cancelled) setSubs(toArray(data)); })
        .catch((err) => { if (!cancelled) setError(extractError(err)); })
        .finally(() => { if (!cancelled) setLoading(false); });
      return () => { cancelled = true; };
    }, [user]);

    const mySubs = useMemo(() => {
      if (!user) return [];
      return subs.filter((s) => String(s.userId) === String(user.id));
    }, [subs, user]);

    const cells = useMemo(() => buildMonthGrid(year, month), [year, month]);

    const eventsByDay = useMemo(() => {
      const map = new Map();
      if (cells.length === 0) return map;
      const first = cells[0].date;
      const last = cells[cells.length - 1].date;
      const rangeStart = new Date(first.getFullYear(), first.getMonth(), first.getDate());
      const rangeEnd = new Date(last.getFullYear(), last.getMonth(), last.getDate(), 23, 59, 59, 999);

      mySubs.forEach((sub) => {
        paymentEventsInRange(sub, rangeStart, rangeEnd).forEach((ev) => {
          const key = toKey(ev.date.getFullYear(), ev.date.getMonth(), ev.date.getDate());
          if (!map.has(key)) map.set(key, []);
          map.get(key).push({ subscription: sub, type: ev.type, isAutopay: ev.isAutopay });
        });
      });

      map.forEach((arr) => arr.sort(compareSubNames));
      return map;
    }, [mySubs, cells]);

    const todayKey = toKey(today.getFullYear(), today.getMonth(), today.getDate());
    const effectiveDay = selectedDay ?? todayKey;
    const selectedEvents = eventsByDay.get(effectiveDay) || [];

    const goPrev = () => {
      if (month === 0) { setMonth(11); setYear(year - 1); } else setMonth(month - 1);
    };
    const goNext = () => {
      if (month === 11) { setMonth(0); setYear(year + 1); } else setMonth(month + 1);
    };

    if (!user) return null;

    return (
      <section className="calendar-page">
        {error && <div className="alert alert-error">{error}</div>}

        {loading ? (
          <div className="loader">Загрузка…</div>
        ) : mySubs.length === 0 ? (
          <div className="empty">
            <p>Пока нет подписок — создайте первую, чтобы увидеть её в календаре.</p>
            <Link to="/subscriptions" className="btn btn-primary">К подпискам</Link>
          </div>
        ) : (
          <div className="calendar-layout">
            <div className="panel calendar-panel">
              <div className="calendar-nav">
                <button className="btn" onClick={goPrev} aria-label="Предыдущий месяц">←</button>
                <h2 className="calendar-title">{MONTH_NAMES[month]} {year}</h2>
                <button className="btn" onClick={goNext} aria-label="Следующий месяц">→</button>
              </div>

              <div className="calendar-grid" role="grid">
                {WEEKDAY_NAMES.map((w) => (
                  <div key={w} className="calendar-weekday">{w}</div>
                ))}
                {cells.map((cell) => {
                  const dayEvents = eventsByDay.get(cell.key) || [];
                  const isToday = cell.key === todayKey;
                  const isSelected = cell.key === effectiveDay;
                  const cls = [
                    'calendar-day',
                    cell.inMonth ? '' : 'out-of-month',
                    isToday ? 'today' : '',
                    isSelected ? 'selected' : '',
                  ].filter(Boolean).join(' ');

                  return (
                    <button
                      key={cell.key}
                      type="button"
                      className={cls}
                      onClick={() => setSelectedDay(cell.key)}
                      aria-label={`${cell.date.toLocaleDateString('ru-RU')}, событий: ${dayEvents.length}`}
                    >
                      <span className="calendar-day-num">{cell.date.getDate()}</span>

                      {dayEvents.length > 0 && (
                        <div className="calendar-events">
                            {
                            dayEvents.slice(0, 2).map((ev, idx) => {
                            const subId = ev.subscription.id;
                            const isStart = ev.type === 'start';
                            const isAutopayPayment = ev.isAutopay && !isStart;

                            let dotColor = getColor(subId);
                            let dotLetter = null;
                            let autopayColor = '#6b7280';
                            // if (isAutopayPayment) {
                            //     dotColor = '#6b7280';
                            //     dotLetter = 'A';
                            // } else {
                            //     dotColor = getColor(subId);
                            // }

                            const rowStyle = isStart
                                ? { background: withOpacity(getColor(subId), 0.2) }
                                : isAutopayPayment
                                ? undefined
                                : { background: withOpacity(autopayColor, 0.2) };

                            const label = isStart
                                ? 'начало подписки'
                                : isAutopayPayment ? 'автоплатёж' : 'ожидаемый платёж';

                            return (
                                <div
                                key={`${subId}-${ev.type}-${idx}`}
                                className={
                                    'calendar-event' +
                                    (isStart ? ' start' : '') +
                                    (isAutopayPayment ? ' autopay-payment' : '')
                                }
                                style={rowStyle}
                                title={`${ev.subscription.subName} — ${label}`}
                                >
                                <CalendarEventDot color={dotColor} letter={dotLetter} />
                                <span className="calendar-event-name">
                                    {ev.subscription.subName}
                                </span>
                                </div>
                            );
                            })}
                            {dayEvents.length > 2 && (
                                <div className="calendar-event-more">+{dayEvents.length - 2}</div>
                            )}
                        </div>
                      )}
                    </button>
                  );
                })}
              </div>
            </div>

            <aside className="panel calendar-day-panel">
              <h3 className="calendar-day-panel-title">{formatDateLong(effectiveDay)}</h3>
              {selectedEvents.length === 0 ? (
                <p className="muted small">В этот день событий по подпискам нет.</p>
              ) : (
                <ul className="day-events">
                  {selectedEvents.map(({ subscription: s, type, isAutopay }, idx) => {
                    const isStart = type === 'start';
                    const label = isStart
                        ? ' — начало подписки'
                        : isAutopay ? ' — автоплатёж' : ' — ожидаемый платёж';
                    return (
                      <li key={`${s.id}-${idx}`} className="day-event">
                        <button
                            type="button"
                            className="day-event-color-btn"
                            onClick={() =>
                            setOpenPickerId(openPickerId === s.id ? null : s.id)
                            }
                            title="Изменить цвет подписки"
                            aria-label="Изменить цвет подписки"
                        >
                            <span
                            className="day-event-color"
                            style={{ background: getColor(s.id) }}
                            />
                        </button>
                        {/* <span
                          className="day-event-color"
                          style={{ background: colorForId(s.id) }}
                        /> */}

                        <Link to={`/subscriptions/${s.id}`}>
                            {s.subName}
                        </Link>
                        <span className="muted small">
                          {label} · {formatMoney(s.subCost, s.subCurrency)}
                        </span>

                        {openPickerId === s.id && (
                          <div className="color-picker">
                            <div className="color-picker-grid">
                                {PRESET_COLORS.map((c) => (
                                    <button
                                        key={c}
                                        type="button"
                                        className={`color-swatch${colorOverrides[s.id] === c ? ' selected' : ''}`}
                                        style={{ background: c }}
                                        onClick={() => handleColorChange(s.id, c)}
                                        aria-label={`Цвет ${c}`}
                                    />
                                ))}
                            </div>

                            {/* user's color - native color picker */}
                            <label className="color-custom-row" title="Выбрать свой цвет">
                                <span
                                    className="color-custom-preview"
                                    style={{
                                    background:
                                        colorOverrides[s.id] ||
                                        'conic-gradient(from 0deg, #ef4444, #eab308, #22c55e, #3b82f6, #8b5cf6, #ef4444)',
                                    }}
                                />
                                <span className="color-custom-label">Свой цвет</span>
                                <input
                                    type="color"
                                    className="color-custom-input"
                                    value={toHexColor(colorOverrides[s.id] || colorForId(s.id))}
                                    onChange={(e) => handleColorChange(s.id, e.target.value)}
                                />
                            </label>

                            {colorOverrides[s.id] && (
                                <button
                                    type="button"
                                    className="color-reset"
                                    onClick={() => handleColorChange(s.id, null)}
                                >
                                    По умолчанию
                                </button>
                            )}
                          </div>
                        )}
                      </li>
                    );
                  })}
                </ul>
              )}

              <Link
                  to="/subscriptions"
                  state={{
                    showForm: true,
                    initialStartDate: effectiveDay,
                    returnTo: '/calendar',
                    returnSelectedDay: effectiveDay,
                  }}
                  className="add-sub-from-calendar"
              >
                + Новая подписка
              </Link>
            </aside>
          </div>
        )}
      </section>
    );
  }