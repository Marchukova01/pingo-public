import { Link } from 'react-router-dom';
import { formatMoney, formatDate, formatPeriod } from '../utils/format';

export default function SubscriptionCard({ subscription: s, onDelete, deleting }) {
  const pm = s.subPaymentMethod || {};
  const rem = s.subRemainder || {};

  return (
    <article className={`card${deleting ? ' card-deleting' : ''}`}>
      <header className="card-head">
        <h3>
          <Link to={`/subscriptions/${s.id}`} className="card-title-link">
            {s.subName}
          </Link>
        </h3>
        <div className="badges">
          <span className="badge">{s.subCurrency}</span>
          {s.subIsTrial && <span className="badge badge-trial">Trial</span>}
          {s.subAutopayment && <span className="badge badge-auto">Авто</span>}
        </div>
      </header>

      <div className="price">
        {formatMoney(s.subCost, s.subCurrency)}
        <span className="muted small"> · {'каждые '+formatPeriod(s.subPeriod)}</span>
      </div>

      <dl className="card-meta">
        <div>
          <dt>Первый период</dt>
          <dd>{formatDate(s.subStartDate)} - {formatDate(s.subEndDate)}</dd>
        </div>

        {s.subAutopayment && s.nextPaymentDate && (
          <div>
            <dt>Ожидаемый автоплатёж</dt>
            <dd>{formatDate(s.nextPaymentDate)}</dd>
          </div>
        )}

        {!s.subAutopayment && s.manualActiveUntil && <div><dt>Продлена до</dt><dd>{formatDate(s.manualActiveUntil)}</dd></div>}

        {(pm.bankName || pm.cardNumber) && (
          <div>
            <dt>Оплата</dt>
            <dd>{[pm.bankName, pm.cardNumber].filter(Boolean).join(' · ')}</dd>
          </div>
        )}

        {rem.remainderOn && (
          <div>
            <dt>Напоминание</dt>
            <dd>за {rem.remainderDaysInAdvance} дн.</dd>
          </div>
        )}
      </dl>

      {/* {s.subDescription && <p className="muted">{s.subDescription}</p>} */}
      {s.subDescription && <p>{s.subDescription}</p>}

      <div className="card-actions">
        <Link to={`/subscriptions/${s.id}`} className="card-link">Подробнее →</Link>
        <button
          className="btn btn-danger"
          onClick={() => onDelete?.(s)}
          disabled={deleting}
        >
          {deleting ? 'Удаление…' : 'Удалить'}
        </button>
      </div>
    </article>
  );
}
