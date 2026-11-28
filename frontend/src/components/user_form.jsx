import { useState } from 'react';
import { toMinorUnits, CURRENCY_OPTIONS, CURRENCY } from '../utils/format';

const EMPTY = { userName: '', 
                password: '',
                confirmPassword: '',
                userCurrency: CURRENCY,
                userSalary: '',
                userNotifications: {
                    notifsEnableAny: true,
                    notifsEnableDefault: true,
                    notifsDaysInAdvance: 3,
                },
};

const inputValue = (e) => (e.target.type === 'checkbox' ? e.target.checked : e.target.value);

export default function UserForm({ onSubmit, submitting, error }) {
    const [form, setForm] = useState(EMPTY);
    const [localError, setLocalError] = useState('');

    const setPath = (path, value) => {
        setForm((f) => {
          const keys = path.split('.');
          const next = { ...f };
          let cur = next;
          for (let i = 0; i < keys.length - 1; i++) {
            cur[keys[i]] = { ...cur[keys[i]] };
            cur = cur[keys[i]];
          }
          cur[keys[keys.length - 1]] = value;
          return next;
        });
    };

    // ── Submit: приводим типы и отдаём родителю ────────────────────────
    const submit = async (e) => {
        e.preventDefault();
        setLocalError('');
        if (form.password !== form.confirmPassword) {
            setLocalError('Пароли не совпадают');
            return;
        }

        const payload = {
            userName: form.userName.trim(),
            password: form.password,
            userCurrency: form.userCurrency,                       // ← отправляем
            userSalary: toMinorUnits(form.userSalary),             // ← рубли → копейки | null
            userNotifications: {
                notifsEnableAny: form.userNotifications.notifsEnableAny,
                notifsEnableDefault: form.userNotifications.notifsEnableDefault,
                notifsDaysInAdvance: Number(form.userNotifications.notifsDaysInAdvance) || 0,
            },
        };

        const ok = await onSubmit(payload);
        if (ok) {
            setForm((f) => ({
                ...EMPTY,
                userNotifications: f.userNotifications,   // ← сохранить настройки
            }));
        }
    };

    const anyOn = form.userNotifications.notifsEnableAny;

    return (
    <form className="form" onSubmit={submit}>
        {(error || localError) && <div className="alert alert-error">{error || localError}</div>}

        <div className="form-row">
            <label>
                Имя *
                <input
                name="userName"
                type="text"
                value={form.userName}
                onChange={(e) => setPath('userName', inputValue(e))}
                required
                minLength={1}
                maxLength={20}
                placeholder="User"
                />
            </label>

            <label>
                Валюта *
                <select
                    value={form.userCurrency}
                    onChange={(e) => setPath('userCurrency', inputValue(e))}
                    required
                >
                    {CURRENCY_OPTIONS.map((o) => (
                    <option key={o.value} value={o.value}>{o.label}</option>
                    ))}
                </select>
            </label>

            <label>
                Зарплата <span className="muted small">(необязательно)</span>
                <input
                name="userSalary"
                type="number"
                min="0"
                step="0.01"
                value={form.userSalary}
                onChange={(e) => setPath('userSalary', inputValue(e))}
                placeholder="..."
                />
            </label>
        </div>

        <div className="form-row">
            <label>
                Пароль *
                <input name="password" type="password" value={form.password}
                    onChange={(e) => setPath('password', e.target.value)}
                    autoComplete="new-password" minLength={8} maxLength={256} required />
            </label>
            <label>
                Повторите пароль *
                <input name="confirmPassword" type="password" value={form.confirmPassword}
                    onChange={(e) => setPath('confirmPassword', e.target.value)}
                    autoComplete="new-password" minLength={8} maxLength={256} required />
            </label>
        </div>

        <fieldset className="form-section">
            <legend>Уведомления</legend>

            <label className="checkbox-label">
                <input
                    type="checkbox"
                    checked={form.userNotifications.notifsEnableAny}
                    onChange={(e) => setPath('userNotifications.notifsEnableAny', inputValue(e))}
                />
                Разрешить уведомления
            </label>

            <label className="checkbox-label">
                <input
                    type="checkbox"
                    checked={form.userNotifications.notifsEnableDefault}
                    onChange={(e) => setPath('userNotifications.notifsEnableDefault', inputValue(e))}
                    disabled={!anyOn}
                />
                Уведомления для новой подписки
            </label>

            <label>
                За сколько дней предупреждать
                <input
                    type="number"
                    min="0"
                    max="30"
                    value={form.userNotifications.notifsDaysInAdvance}
                    onChange={(e) => setPath('userNotifications.notifsDaysInAdvance', inputValue(e))}
                    disabled={!anyOn}
                />
            </label>
        </fieldset>

        {/* Кнопка отправки ───────────────────────────────────────── */}
        <div className="form-actions">
            <button className="btn btn-primary" disabled={submitting}>
                {submitting ? 'Создание…' : 'Создать пользователя'}
            </button>
        </div>
    </form>
    );
}
