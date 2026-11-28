import { formatDate } from '../utils/format';

export default function UserCard({ user, active, onClick }) {
    const n = user.userNotifications || {};

    return (
        <article className={`card${isCurrent ? ' card-current' : ''}`}>
            <header className="card-head">
                <h3>{user.userName}</h3>
                <div className="badges">
                    <span className="badge">{user.userCurrency}</span>
                    {isCurrent && <span className="badge badge-current">Текущий</span>}
                </div>
            </header>
    
            <dl className="card-meta">
                <div>
                    <dt>Зарплата</dt>
                    <dd>
                    {user.userSalary == null
                        ? <span className="muted">не указана</span>
                        : formatMoney(user.userSalary, user.userCurrency)}
                    </dd>
                </div>
                <div>
                    <dt>Уведомления</dt>
                    <dd>
                    {n.notifsEnableAny
                        ? `вкл${n.notifsEnableDefault ? ' (по умолч.)' : ''}, за ${n.notifsDaysInAdvance} дн.`
                        : <span className="muted">выкл</span>}
                    </dd>
                </div>
                <div>
                    <dt>Профиль создан</dt>
                    <dd>{formatDate(user.createDate, 'long')}</dd>
                </div>
            </dl>
    
            {onSelect && !isCurrent && (
                <div className="card-actions">
                    <button className="btn btn-primary" onClick={() => onSelect(user)}>
                    Это я
                    </button>
                </div>
            )}
        </article>
    );
}