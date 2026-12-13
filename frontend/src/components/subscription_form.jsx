import { useState } from 'react';
import { SUBSCRIPTION_CATEGORIES } from '../utils/categories';
import {
    UNITS_OPTIONS, CURRENCY_OPTIONS, CURRENCY, todayStr, toMinorUnits,
} from '../utils/format';

// const EMPTY = {
//   subName: '',
//   subDescription: '',
//   subCost: '',
//   subCurrency: CURRENCY,
//   subPeriod: { count: 1, units: 'months' },
//   subIsTrial: false,
//   subStartDate: todayStr(),
//   subEndDate: '',                            
//   subAutopayment: false,
//   subPaymentMethod: { bankName: '', cardNumber: '' },
//   subProductUrl: '',
//   subRemainder: { remainderOn: true, remainderDaysInAdvance: 3 },
// };

const makeEmpty = (defaultRemainder) => ({
  subName: '',
  subCategory: '',
  subDescription: '',
  subCost: '',
  subCurrency: CURRENCY,
  subPeriod: { count: 1, units: 'months' },
  subIsTrial: false,
  subStartDate: todayStr(),
  subEndDate: '',
  subAutopayment: false,
  subPaymentMethod: { bankName: '', cardNumber: '' },
  subProductUrl: '',
  subRemainder: {
    remainderOn: defaultRemainder?.remainderOn ?? true,
    remainderDaysInAdvance: defaultRemainder?.remainderDaysInAdvance ?? 3,
  },
});

const inputValue = (e) => (e.target.type === 'checkbox' ? e.target.checked : e.target.value);
const trimOrNull = (s) => {
  const v = (s || '').trim();
  return v === '' ? null : v;
};

export default function SubscriptionForm({ userId, onSubmit, onCancel, submitting, defaultRemainder, error }) {
  const [form, setForm] = useState(() => makeEmpty(defaultRemainder)); 

  // const [form, setForm] = useState(EMPTY);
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

  const submit = async (e) => {
    e.preventDefault();
    setLocalError('');

    if (!form.subStartDate) {
      setLocalError('Укажите дату начала подписки');
      return;
    }
    
    const bankName = trimOrNull(form.subPaymentMethod.bankName);
    const cardNumber = trimOrNull(form.subPaymentMethod.cardNumber);

    const subPaymentMethod =
      bankName === null && cardNumber === null
        ? null                                  // ← пусто → null
        : { bankName, cardNumber };             // ← хоть одно поле → объект

    const payload = {
      userId,
      subName: form.subName.trim(),
      subCategory: form.subCategory || null,
      subDescription: trimOrNull(form.subDescription),
      subCost: toMinorUnits(form.subCost) ?? 0,
      subCurrency: form.subCurrency,
      subPeriod: {
        count: Number(form.subPeriod.count) || 1,
        units: form.subPeriod.units,
      },
      subIsTrial: form.subIsTrial,
      subStartDate: form.subStartDate,
      subEndDate: form.subEndDate || null,
      subAutopayment: form.subAutopayment,
      subPaymentMethod,
      subProductUrl: trimOrNull(form.subProductUrl),
      subRemainder: {
        remainderOn: form.subRemainder.remainderOn,
        remainderDaysInAdvance: Number(form.subRemainder.remainderDaysInAdvance) || 0,
      },
    };

    const ok = await onSubmit(payload);
    // if (ok) setForm(EMPTY);
    if (ok) setForm(makeEmpty(defaultRemainder));
  };

  const remainderOn = form.subRemainder.remainderOn;
  const shownError = error || localError;

  return (
    <form className="form" onSubmit={submit}>
      {shownError && <div className="alert alert-error">{shownError}</div>}

      <label>
        Название сервиса *
        <input
          value={form.subName}
          onChange={(e) => setPath('subName', inputValue(e))}
          required
          maxLength={20}
          placeholder="YandexMusic, Netflix, Spotify…"
        />
      </label>

      <label>
        Описание <span className="muted small">(необязательно)</span>
        <textarea
          rows={2}
          value={form.subDescription}
          onChange={(e) => setPath('subDescription', inputValue(e))}
        />
      </label>

      <label>
        Категория
        <select value={form.subCategory} onChange={(e) => setPath('subCategory', inputValue(e))}>
          <option value="">Определить автоматически</option>
          {SUBSCRIPTION_CATEGORIES.map((category) => <option key={category} value={category}>{category}</option>)}
        </select>
      </label>

      <div className="form-row">
        <label>
          Стоимость за период *
          <input
            type="number"
            min="0"
            step="0.01"
            value={form.subCost}
            onChange={(e) => setPath('subCost', inputValue(e))}
            required
            placeholder="300"
          />
        </label>
        <label>
          Валюта *
          <select
            value={form.subCurrency}
            onChange={(e) => setPath('subCurrency', inputValue(e))}
            required
          >
            {CURRENCY_OPTIONS.map((o) => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>
        </label>
      </div>

      <fieldset className="form-section">
        <legend>Срок действия</legend>
        <div className="form-row">
          <label>
            Каждые *
            <input
              type="number"
              min="1"
              max="365"
              value={form.subPeriod.count}
              onChange={(e) => setPath('subPeriod.count', inputValue(e))}
              required
              placeholder="1"
            />
          </label>
          <label>
            Период *
            <select
              value={form.subPeriod.units}
              onChange={(e) => setPath('subPeriod.units', inputValue(e))}
              required
            >
              {UNITS_OPTIONS.map((o) => (
                <option key={o.value} value={o.value}>{o.label}</option>
              ))}
            </select>
          </label>
        </div>
      </fieldset>

      <div className="form-row">
        <label>
          Дата начала *
          <input
            type="date"
            value={form.subStartDate}
            onChange={(e) => setPath('subStartDate', inputValue(e))}
            required
          />
        </label>
        <label>
          Конец первого периода <span className="muted small">(опционально)</span>
          <input
            type="date"
            value={form.subEndDate}
            onChange={(e) => setPath('subEndDate', inputValue(e))}
            min={form.subStartDate || undefined}
          />
        </label>
      </div>
      <p className="muted small hint">
        Если не указать дату, она рассчитывается по началу и периодичности. Следующий платёж показывается только при автоплатеже.
      </p>

      <label className="checkbox-label">
        <input
          type="checkbox"
          checked={form.subIsTrial}
          onChange={(e) => setPath('subIsTrial', inputValue(e))}
        />
        Пробная подписка
      </label>

      <label className="checkbox-label">
        <input
          type="checkbox"
          checked={form.subAutopayment}
          onChange={(e) => setPath('subAutopayment', inputValue(e))}
        />
        Автоплатёж включён
      </label>

      <fieldset className="form-section">
        <legend>Способ оплаты <span className="muted small">(необязательно)</span></legend>
        <div className="form-row">
          <label>
            Банк
            <input
              value={form.subPaymentMethod.bankName}
              onChange={(e) => setPath('subPaymentMethod.bankName', inputValue(e))}
              placeholder="AlphaBank"
            />
          </label>
          <label>
            Номер карты/счёта
            <input
              value={form.subPaymentMethod.cardNumber}
              onChange={(e) => setPath('subPaymentMethod.cardNumber', inputValue(e))}
              placeholder="****3242"
              maxLength={32}
            />
          </label>
        </div>
      </fieldset>

      <label>
        Ссылка на продукт <span className="muted small">(необязательно)</span>
        <input
          type="url"
          value={form.subProductUrl}
          onChange={(e) => setPath('subProductUrl', inputValue(e))}
          placeholder="https://music.yandex.ru"
        />
      </label>

      <fieldset className="form-section">
        <legend>Напоминание о списании</legend>

        <label className="checkbox-label">
          <input
            type="checkbox"
            checked={form.subRemainder.remainderOn}
            onChange={(e) => setPath('subRemainder.remainderOn', inputValue(e))}
          />
          Напоминать заранее
        </label>

        <label>
          За сколько дней
          <input
            type="number"
            min="0"
            max="30"
            value={form.subRemainder.remainderDaysInAdvance}
            onChange={(e) => setPath('subRemainder.remainderDaysInAdvance', inputValue(e))}
            disabled={!remainderOn}
          />
        </label>
      </fieldset>

      {/* <div className="form-actions">
        <button className="btn btn-primary" disabled={submitting}>
          {submitting ? 'Создание…' : 'Добавить подписку'}
        </button>
      </div> */}

      <div className="form-actions">
        {/* кнопка «Отмена» — только если onCancel передан */}
        {onCancel && (
          <button
            type="button"
            className="btn btn-ghost"
            onClick={onCancel}
            disabled={submitting}
          >
            Отмена
          </button>
        )}
        <button className="btn btn-primary" disabled={submitting}>
          {submitting ? 'Создание…' : 'Добавить подписку'}
        </button>
      </div>
    </form>
  );
}
