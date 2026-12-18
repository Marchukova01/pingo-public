import { useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import * as subsApi from '../api/subscriptions';
import { extractError } from '../api/client';
import { useCurrentUser } from '../context/current_user_context';
import { formatMoney, formatDate, formatPeriod } from '../utils/format';
import { SUBSCRIPTION_CATEGORIES } from '../utils/categories';

export default function SubscriptionDetailPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { user } = useCurrentUser();

  const [sub, setSub] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [deleting, setDeleting] = useState(false);
  const [showExtension, setShowExtension] = useState(false);
  const [activeUntil, setActiveUntil] = useState('');
  const [extending, setExtending] = useState(false);
  const [extensionError, setExtensionError] = useState('');
  const [categorySaving, setCategorySaving] = useState(false);
  const [categoryError, setCategoryError] = useState('');

  useEffect(() => {
    if (!user) return;
    let cancelled = false;
    setLoading(true);
    setError('');
    subsApi
      .getSubscription(id)
      .then((data) => {
        if (cancelled) return;
        if (String(data.userId) !== String(user.id)) {
          setError('Подписка не найдена');
          return;
        }
        setSub(data);
      })
      .catch((err) => { if (!cancelled) setError(extractError(err)); })
      .finally(() => { if (!cancelled) setLoading(false); });
    return () => { cancelled = true; };
  }, [id, user]);

  const handleDelete = async () => {
    if (!sub) return;
    if (!window.confirm(`Удалить подписку «${sub.subName}»?`)) return;
    setDeleting(true);
    try {
      await subsApi.removeSubscription(sub.id);
      navigate('/subscriptions', { replace: true });
    } catch (err) {
      alert(extractError(err));
      setDeleting(false);
    }
  };

  const handleExtend = async (event) => {
    event.preventDefault();
    setExtending(true);
    setExtensionError('');
    try {
      const updated = await subsApi.extendManualSubscription(sub.id, activeUntil);
      setSub(updated);
      setShowExtension(false);
      setActiveUntil('');
    } catch (err) {
      setExtensionError(extractError(err));
    } finally { setExtending(false); }
  };

  const updateCategory = async (category) => {
    setCategorySaving(true);
    setCategoryError('');
    try {
      const updated = await subsApi.patchSubscription(sub.id, { subCategory: category || null });
      setSub(updated);
    } catch (err) {
      setCategoryError(extractError(err));
    } finally { setCategorySaving(false); }
  };

  if (loading) return <div className="loader">Загрузка…</div>;

  if (error) {
    return (
      <section>
        <div className="page-head">
          <h1>Подписка</h1>
          <Link to="/subscriptions" className="btn">← К списку</Link>
        </div>
        <div className="alert alert-error">{error}</div>
      </section>
    );
  }

  if (!sub) return null;

  const pm = sub.subPaymentMethod || {};
  const rem = sub.subRemainder || {};

  return (
    <section className="subscription-detail-page">
      <div className="page-head">
        <h1>{sub.subName}</h1>
        <div className="toolbar-inline">
          <Link to="/subscriptions" className="btn">← К списку</Link>
          <button
            className="btn btn-danger"
            onClick={handleDelete}
            disabled={deleting}
          >
            {deleting ? 'Удаление…' : 'Удалить'}
          </button>
        </div>
      </div>

      {sub.subDescription && (
        <div className="panel">
          <h2 className="panel-title">Описание</h2>
          <p>{sub.subDescription}</p>
        </div>
      )}

      <div className="panel">
        <h2 className="panel-title">Категория для аналитики</h2>
        <label>
          Выберите категорию
          <select value={sub.subCategory || 'Другое'} disabled={categorySaving} onChange={(event) => updateCategory(event.target.value)}>
            {SUBSCRIPTION_CATEGORIES.map((category) => <option key={category} value={category}>{category}</option>)}
          </select>
        </label>
        <button className="btn" type="button" disabled={categorySaving} onClick={() => updateCategory(null)}>Определить автоматически</button>
        {categoryError && <div className="alert alert-error" role="alert">{categoryError}</div>}
      </div>

      <div className="panel">
        <h2 className="panel-title">Стоимость и период</h2>
        <dl className="details">
          <dt>Стоимость</dt>
          <dd>{formatMoney(sub.subCost, sub.subCurrency)}</dd>

          <dt>Периодичность</dt>
          <dd>{formatPeriod(sub.subPeriod)}</dd>

          <dt>Дата начала подписки</dt>
          <dd>{formatDate(sub.subStartDate, 'long')}</dd>

          <dt>Конец первого периода</dt>
          <dd>{formatDate(sub.subEndDate, 'long')}</dd>

          {!sub.subAutopayment && <>
            <dt>Действует до</dt>
            <dd>{formatDate(sub.manualActiveUntil || sub.subEndDate, 'long')}</dd>
          </>}

          {sub.subAutopayment && (
            <>
              <dt>Ожидаемый автоплатёж</dt>
              <dd>{sub.nextPaymentDate ? formatDate(sub.nextPaymentDate, 'long') : '—'}</dd>
            </>
          )}

          <dt>Автоплатёж</dt>
          <dd>{sub.subAutopayment ? 'включён' : 'выключен'}</dd>

          <dt>Пробный период</dt>
          <dd>{sub.subIsTrial ? 'да' : 'нет'}</dd>
        </dl>
      </div>

      {!sub.subAutopayment && <div className="panel">
        <h2 className="panel-title">Ручное продление</h2>
        <p className="muted">Укажите дату, до которой подписка оплачена и действует. Pingo рассчитает предполагаемые списания с шагом {formatPeriod(sub.subPeriod)} до этой даты. Суммы можно исправить во вкладке «Аналитика».</p>
        {!showExtension ? <button className="btn btn-primary" type="button" onClick={() => setShowExtension(true)}>Продлил до…</button> :
          <form className="form" onSubmit={handleExtend}>
            <label>Действует до (включительно)
              <input type="date" value={activeUntil} min={new Date(new Date(`${sub.manualActiveUntil || sub.subEndDate}T12:00:00Z`).getTime() + 86400000).toISOString().slice(0, 10)} onChange={(event) => setActiveUntil(event.target.value)} required />
            </label>
            {extensionError && <div className="alert alert-error" role="alert">{extensionError}</div>}
            <div className="form-actions">
              <button className="btn" type="button" disabled={extending} onClick={() => { setShowExtension(false); setExtensionError(''); }}>Отмена</button>
              <button className="btn btn-primary" type="submit" disabled={extending}>{extending ? 'Сохранение…' : 'Сохранить продление'}</button>
            </div>
          </form>}
      </div>}

      {(pm.bankName || pm.cardNumber) && (
        <div className="panel">
          <h2 className="panel-title">Способ оплаты</h2>
          <dl className="details">
            <dt>Банк</dt>
            <dd>{pm.bankName || '—'}</dd>

            <dt>Номер карты/счёта</dt>
            <dd className="mono">{`****${pm.cardNumber}` || '—'}</dd>
          </dl>
        </div>
      )}

      <div className="panel">
        <h2 className="panel-title">Напоминание</h2>
        <dl className="details">
          <dt>Включено</dt>
          <dd>{rem.remainderOn ? 'да' : 'нет'}</dd>

          <dt>За сколько дней</dt>
          <dd>{rem.remainderDaysInAdvance ?? 0} дн.</dd>
        </dl>
      </div>

      {sub.subProductUrl && (
        <div className="panel">
          <h2 className="panel-title">Ссылка</h2>
          <a href={sub.subProductUrl} target="_blank" rel="noreferrer noopener">
            {sub.subProductUrl}
          </a>
        </div>
      )}

      <div className="panel">
        <dl className="details">
          <dt>Создана</dt>
          <dd>{formatDate(sub.createDate, 'long')}</dd>

          <dt>Обновлена</dt>
          <dd>{formatDate(sub.updateDate, 'long')}</dd>
        </dl>
      </div>
    </section>
  );
}
