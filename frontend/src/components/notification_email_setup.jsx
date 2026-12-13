import { useState } from 'react';
import * as emailApi from '../api/notification_email';
import { extractError } from '../api/client';
import { useCurrentUser } from '../context/current_user_context';

export default function NotificationEmailSetup() {
  const { user, updateUser } = useCurrentUser();
  const [email, setEmail] = useState(user.notificationEmail || '');
  const [currentPassword, setCurrentPassword] = useState('');
  const [code, setCode] = useState('');
  const [codeSent, setCodeSent] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');

  const requestCode = async (event) => {
    event.preventDefault();
    setBusy(true);
    setError('');
    setMessage('');
    try {
      await emailApi.requestVerification(email.trim(), currentPassword);
      setCodeSent(true);
      setCurrentPassword('');
      setMessage('Код отправлен на новый адрес. Он действует 10 минут. Прежняя почта остаётся активной до подтверждения.');
    } catch (err) {
      setError(extractError(err));
    } finally {
      setBusy(false);
    }
  };

  const confirmCode = async (event) => {
    event.preventDefault();
    setBusy(true);
    setError('');
    setMessage('');
    try {
      const updated = await emailApi.verifyEmail(code);
      updateUser(updated);
      setEmail(updated.notificationEmail || '');
      setCode('');
      setCodeSent(false);
      setMessage('Адрес подтверждён. На него можно получать напоминания и коды восстановления пароля.');
    } catch (err) {
      setError(extractError(err));
    } finally {
      setBusy(false);
    }
  };

  const removeEmail = async () => {
    setBusy(true);
    setError('');
    setMessage('');
    try {
      const updated = await emailApi.removeEmail(currentPassword);
      updateUser(updated);
      setEmail('');
      setCode('');
      setCodeSent(false);
      setCurrentPassword('');
      setMessage('Почта удалена. Восстановление пароля по почте теперь недоступно.');
    } catch (err) {
      setError(extractError(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="panel">
      <h2>Почта аккаунта</h2>
      {user.notificationEmail && <p>Подтверждённый адрес: <strong>{user.notificationEmail}</strong></p>}
      <p className="muted small">На эту почту приходят напоминания и коды восстановления пароля. Новый адрес нужно подтвердить кодом.</p>
      {error && <div className="alert alert-error" role="alert">{error}</div>}
      {message && <div className="alert" role="status">{message}</div>}
      <form className="form" onSubmit={requestCode}>
        <label>Электронная почта
          <input type="email" value={email} onChange={(event) => setEmail(event.target.value)}
            autoComplete="email" maxLength={254} required />
        </label>
        {user.passwordEnabled && <label>Текущий пароль для смены или удаления почты
          <input type="password" value={currentPassword} onChange={(event) => setCurrentPassword(event.target.value)}
            autoComplete="current-password" required />
        </label>}
        <button className="btn btn-primary" disabled={busy}>
          {busy ? 'Отправка…' : user.notificationEmail ? 'Сменить почту' : 'Добавить почту'}
        </button>
      </form>
      {codeSent && <form className="form" onSubmit={confirmCode}>
        <label>Код из письма
          <input type="text" inputMode="numeric" autoComplete="one-time-code" pattern="[0-9]{6}"
            value={code} onChange={(event) => setCode(event.target.value)} maxLength={6} required />
        </label>
        <button className="btn btn-primary" disabled={busy}>Подтвердить адрес</button>
      </form>}
      {user.notificationEmail && <button type="button" className="btn" onClick={removeEmail}
        disabled={busy || (user.passwordEnabled && !currentPassword)}>
        Удалить адрес
      </button>}
    </div>
  );
}
