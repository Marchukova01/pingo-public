import { useEffect, useState } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { requestPasswordRecovery, resetPassword } from '../api/auth';
import { extractError } from '../api/client';
import Logo from '../components/logo.jsx';
import { useCurrentUser } from '../context/current_user_context';

export default function PasswordRecoveryPage() {
  const location = useLocation();
  const { updateUser } = useCurrentUser();
  const fromProfile = location.state?.fromProfile === true;
  const [userName, setUserName] = useState(() => location.state?.userName || '');
  const [code, setCode] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [requested, setRequested] = useState(false);
  const [complete, setComplete] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [resendAfter, setResendAfter] = useState(0);
  const [secondsRemaining, setSecondsRemaining] = useState(0);

  useEffect(() => {
    if (!resendAfter) return undefined;
    const update = () => setSecondsRemaining(Math.max(0, Math.ceil((resendAfter - Date.now()) / 1000)));
    update();
    const timer = window.setInterval(update, 1000);
    return () => window.clearInterval(timer);
  }, [resendAfter]);

  const request = async (event) => {
    event.preventDefault();
    setBusy(true);
    setError('');
    try {
      await requestPasswordRecovery(userName.trim());
      setRequested(true);
      setResendAfter(Date.now() + 60_000);
    } catch (err) {
      setError(extractError(err));
    } finally {
      setBusy(false);
    }
  };

  const reset = async (event) => {
    event.preventDefault();
    if (newPassword !== confirmPassword) {
      setError('Пароли не совпадают');
      return;
    }
    setBusy(true);
    setError('');
    try {
      await resetPassword({ userName: userName.trim(), code, newPassword });
      updateUser(null);
      setComplete(true);
    } catch (err) {
      setError(err?.response?.data?.error?.code === 'INVALID_RESET_CODE'
        ? 'Неверный или просроченный код' : extractError(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <main className="onboarding">
      <section className="onboarding-card login-card">
        <div className="onboarding-logo"><Logo size={72} /></div>
        <h1>{fromProfile ? 'Смена пароля' : 'Восстановление пароля'}</h1>
        {error && <p className="login-error" role="alert">{error}</p>}
        {complete ? (
          <p>Пароль изменён. <Link to="/login">Войти</Link></p>
        ) : (
          <>
            <p className="muted small">Код придёт на подтверждённый адрес почты в профиле. Если адрес не был подтверждён, восстановление через почту недоступно.</p>
            <form className="form login-form" onSubmit={request}>
              <label>Имя пользователя
                <input type="text" value={userName} onChange={(event) => setUserName(event.target.value)}
                  autoComplete="username" maxLength={20} disabled={requested || fromProfile} required />
              </label>
              <button className="btn btn-primary" disabled={busy || secondsRemaining > 0}>
                {requested ? secondsRemaining > 0 ? `Повторить отправку через ${secondsRemaining} с` : 'Отправить код повторно' : 'Отправить код'}
              </button>
            </form>
            {requested && (
              <>
                <p className="small" role="status">Если у аккаунта есть подтверждённая почта, код отправлен. Он действует 10 минут.</p>
                <form className="form login-form" onSubmit={reset}>
                  <label>Код из письма
                    <input type="text" inputMode="numeric" autoComplete="one-time-code" pattern="[0-9]{8}"
                      value={code} onChange={(event) => setCode(event.target.value)} maxLength={8} required />
                  </label>
                  <label>Новый пароль
                    <input type="password" autoComplete="new-password" minLength={8} maxLength={256}
                      value={newPassword} onChange={(event) => setNewPassword(event.target.value)} required />
                  </label>
                  <label>Повторите пароль
                    <input type="password" autoComplete="new-password" minLength={8} maxLength={256}
                      value={confirmPassword} onChange={(event) => setConfirmPassword(event.target.value)} required />
                  </label>
                  <button className="btn btn-primary" disabled={busy}>Сменить пароль</button>
                </form>
              </>
            )}
          </>
        )}
        <p className="small"><Link to="/login">Вернуться ко входу</Link></p>
      </section>
    </main>
  );
}
