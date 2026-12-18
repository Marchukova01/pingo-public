import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import * as usersApi from '../api/users';
import { extractError } from '../api/client';
import { useCurrentUser } from '../context/current_user_context';
import { formatMoney, formatDate } from '../utils/format';
import PasswordSetup from '../components/password_setup.jsx';
import NotificationEmailSetup from '../components/notification_email_setup.jsx';

export default function ProfilePage() {
  const { user, logout } = useCurrentUser();
  const navigate = useNavigate();
  const [deleting, setDeleting] = useState(false);

  if (!user) return null;

  const n = user.userNotifications || {};

  const handleDelete = async () => {
    if (!window.confirm(
      'Удалить свой аккаунт? Все подписки этого пользователя будут удалены безвозвратно.'
    )) return;

    setDeleting(true);
    try {
      await usersApi.removeUser(user.id);
      logout();
      navigate('/login', { replace: true });
    } catch (err) {
      alert(extractError(err));
      setDeleting(false);
    }
  };

  return (
    <section>
      <div className="page-head">
        <h1>Профиль</h1>
      </div>

      <div className="panel">
        <h2>Данные</h2>
        <dl className="details">
          {/* <dt>ID</dt>
          <dd className="mono">{user.id}</dd> */}

          <dt>Имя</dt>
          <dd>{user.userName}</dd>

          <dt>Валюта</dt>
          <dd>{user.userCurrency}</dd>

          <dt>Зарплата</dt>
          <dd>
            {user.userSalary == null
              ? <span className="muted">не указана</span>
              : formatMoney(user.userSalary, user.userCurrency)}
          </dd>

          <dt>Уведомления</dt>
          <dd>
            {n.notifsEnableAny
              ? `вкл${n.notifsEnableDefault ? ' (по умолчанию)' : ''}, напоминать за ${n.notifsDaysInAdvance} дн.`
              : 'выключены'}
          </dd>
        </dl>
      </div>

      <div className="panel">
        {/* <h2>Технические поля</h2> */}
        <dl className="details">
          <dt>Создан</dt>
          <dd>{formatDate(user.createDate, 'long')}</dd>

          <dt>Обновлён</dt>
          <dd>{formatDate(user.updateDate, 'long')}</dd>
        </dl>
      </div>

      {!user.passwordEnabled && <PasswordSetup />}

      <NotificationEmailSetup />

      {user.passwordEnabled && <div className="panel">
        <h2>Пароль</h2>
        <p className="muted small">Для смены пароля отправим код на подтверждённую почту. После смены нужно будет войти заново.</p>
        <button type="button" className="btn btn-primary"
          disabled={!user.notificationEmail || !user.notificationEmailVerified}
          onClick={() => navigate('/recover-password', {
            state: { userName: user.userName, fromProfile: true },
          })}>
          Сменить пароль
        </button>
        {(!user.notificationEmail || !user.notificationEmailVerified) &&
          <p className="muted small">Сначала добавьте и подтвердите почту выше.</p>}
      </div>}

      <div className="panel panel-danger">
        <button
          className="btn btn-danger"
          onClick={handleDelete}
          disabled={deleting}
        >
          {deleting ? 'Удаление…' : 'Удалить аккаунт'}
        </button>
        <p className="muted small">
          Удаление аккаунта необратимо: все подписки будут удалены.
        </p>
      </div>
    </section>
  );
}
