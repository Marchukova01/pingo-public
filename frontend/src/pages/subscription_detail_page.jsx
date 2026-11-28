import { useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import * as subsApi from '../api/subscriptions';
import { extractError } from '../api/client';
import { useCurrentUser } from '../context/current_user_context';
import { formatMoney, formatDate, formatPeriod, formatSubEndDate } from '../utils/format';

export default function SubscriptionDetailPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { user } = useCurrentUser();

  const [sub, setSub] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [deleting, setDeleting] = useState(false);

  useEffect(() => {
    if (!user) return;
    let cancelled = false;
    setLoading(true);
    setError('');
    subsApi
      .getSubscription(id)
      .then((data) => {
        if (cancelled) return;
        // Проверка владельца: чужие подписки не показываем даже по прямому URL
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
    <section>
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
          <h2>Описание</h2>
          <p>{sub.subDescription}</p>
        </div>
      )}

      <div className="panel">
        <h2>Стоимость и период</h2>
        <dl className="details">
          <dt>Стоимость</dt>
          <dd>{formatMoney(sub.subCost, sub.subCurrency)}</dd>

          <dt>Периодичность</dt>
          <dd>{formatPeriod(sub.subPeriod)}</dd>

          <dt>Дата начала подписки</dt>
          <dd>{formatDate(sub.subStartDate, 'long')}</dd>

          <dt>Дата следующего платежа</dt>
          <dd>{formatDate(sub.subEndDate, 'long')}</dd>

          <dt>Автоплатёж</dt>
          <dd>{sub.subAutopayment ? 'включён' : 'выключен'}</dd>

          {/* <dt>Дата окончания подписки</dt>
          <dd>{formatSubEndDate(sub, mode=0)}</dd> */}

          <dt>Пробный период</dt>
          <dd>{sub.subIsTrial ? 'да' : 'нет'}</dd>
        </dl>
      </div>

      {(pm.bankName || pm.cardNumber) && (
        <div className="panel">
          <h2>Способ оплаты</h2>
          <dl className="details">
            <dt>Банк</dt>
            <dd>{pm.bankName || '—'}</dd>

            <dt>Номер карты/счёта</dt>
            <dd className="mono">{pm.cardNumber || '—'}</dd>
          </dl>
        </div>
      )}

      <div className="panel">
        <h2>Напоминание</h2>
        <dl className="details">
          <dt>Включено</dt>
          <dd>{rem.remainderOn ? 'да' : 'нет'}</dd>

          <dt>За сколько дней</dt>
          <dd>{rem.remainderDaysInAdvance ?? 0} дн.</dd>
        </dl>
      </div>

      {sub.subProductUrl && (
        <div className="panel">
          <h2>Ссылка</h2>
          <a href={sub.subProductUrl} target="_blank" rel="noreferrer noopener">
            {sub.subProductUrl}
          </a>
        </div>
      )}

      <div className="panel">
        {/* <h2>Технические поля</h2> */}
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