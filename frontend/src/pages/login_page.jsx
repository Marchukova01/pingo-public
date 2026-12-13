import { useState } from 'react';
import { Link, Navigate, useNavigate, useSearchParams } from 'react-router-dom';
import { useCurrentUser } from '../context/current_user_context';
import { beginTelegramLogin, loginPassword } from '../api/auth';
import { extractError } from '../api/client';
import Logo from '../components/logo.jsx';

export default function LoginPage() {
  const { user, loading, refreshUser } = useCurrentUser();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const [userName, setUserName] = useState('');
  const [password, setPassword] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  if (loading) return <div className="loader">Загрузка…</div>;
  if (user) return <Navigate to="/subscriptions" replace />;

  const submit = async (event) => {
    event.preventDefault();
    setSubmitting(true);
    setError('');
    try {
      await loginPassword({ userName: userName.trim(), password });
      const current = await refreshUser();
      if (!current) throw new Error('Не удалось сохранить вход. Проверьте настройки браузера.');
      navigate('/subscriptions', { replace: true });
    } catch (err) {
      setError(err?.response?.status === 401 ? 'Неверное имя или пароль' : extractError(err));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <main className="onboarding">
      <section className="onboarding-card login-card">
        <div className="onboarding-logo"><Logo size={72} /></div>
        <h1>Войти в Pingo</h1>
        {searchParams.has('error') && <p className="login-error">Не удалось войти через Telegram. Попробуйте ещё раз.</p>}
        {error && <p className="login-error" role="alert">{error}</p>}
        <form className="form login-form" onSubmit={submit}>
          <label>Имя пользователя
            <input type="text" value={userName} onChange={(e) => setUserName(e.target.value)}
              autoComplete="username" maxLength={20} required />
          </label>
          <label>Пароль
            <input type="password" value={password} onChange={(e) => setPassword(e.target.value)}
              autoComplete="current-password" required />
          </label>
          <button className="btn btn-primary login-button" disabled={submitting}>
            {submitting ? 'Вход…' : 'Войти по имени и паролю'}
          </button>
        </form>
        <p className="small"><Link to="/recover-password">Забыли пароль?</Link></p>
        <p className="small">Нет аккаунта? <Link to="/register">Зарегистрироваться</Link></p>
        <div className="login-divider">или</div>
        <button className="btn login-button" type="button" onClick={beginTelegramLogin}>
          Войти через Telegram
        </button>
      </section>
    </main>
  );
}
