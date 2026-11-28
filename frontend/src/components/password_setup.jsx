import { useState } from 'react';
import { setupPassword } from '../api/auth';
import { extractError } from '../api/client';
import { useCurrentUser } from '../context/current_user_context';

export default function PasswordSetup() {
  const { user, updateUser } = useCurrentUser();
  const [userName, setUserName] = useState(user.userName || '');
  const [password, setPassword] = useState('');
  const [confirmation, setConfirmation] = useState('');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const submit = async (event) => {
    event.preventDefault();
    if (password !== confirmation) {
      setError('Пароли не совпадают');
      return;
    }
    setSaving(true);
    setError('');
    try {
      const updated = await setupPassword({ userName: userName.trim(), password });
      updateUser(updated);
      setPassword('');
      setConfirmation('');
    } catch (err) {
      setError(err?.response?.status === 409 ? 'Это имя пользователя уже занято' : extractError(err));
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="panel">
      <h2>Вход по паролю</h2>
      <p className="muted">Укажите уникальное имя и пароль. После этого вы сможете входить в этот же аккаунт без Telegram.</p>
      <form className="form" onSubmit={submit}>
        {error && <div className="alert alert-error" role="alert">{error}</div>}
        <label>Имя пользователя
          <input type="text" value={userName} onChange={(event) => setUserName(event.target.value)}
            autoComplete="username" maxLength={20} required />
        </label>
        <label>Пароль
          <input type="password" value={password} onChange={(event) => setPassword(event.target.value)}
            autoComplete="new-password" minLength={8} maxLength={256} required />
        </label>
        <label>Повторите пароль
          <input type="password" value={confirmation} onChange={(event) => setConfirmation(event.target.value)}
            autoComplete="new-password" minLength={8} maxLength={256} required />
        </label>
        <button className="btn btn-primary" disabled={saving}>{saving ? 'Сохранение…' : 'Добавить вход по паролю'}</button>
      </form>
    </div>
  );
}
