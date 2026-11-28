import { useState } from 'react';
import { Link, Navigate, useNavigate } from 'react-router-dom';
import { registerPassword } from '../api/auth';
import { extractError } from '../api/client';
import { useCurrentUser } from '../context/current_user_context';
import UserForm from '../components/user_form.jsx';
import Logo from '../components/logo.jsx';

export default function OnboardingPage() {
  const { user, loading, refreshUser } = useCurrentUser();
  const navigate = useNavigate();
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  if (loading) return <div className="loader">Загрузка…</div>;
  if (user) return <Navigate to="/subscriptions" replace />;

  const handleSubmit = async (payload) => {
    setSubmitting(true);
    setError('');
    try {
      await registerPassword(payload);
      const current = await refreshUser();
      if (!current) throw new Error('Не удалось сохранить вход. Проверьте настройки браузера.');
      navigate('/subscriptions', { replace: true });
      return true;
    } catch (err) {
      setError(err?.response?.status === 409 ? 'Это имя пользователя уже занято' : extractError(err));
      return false;
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <main className="onboarding">
      <section className="onboarding-card">
        <div className="onboarding-logo"><Logo size={72} /></div>
        <h1>Создать аккаунт Pingo</h1>
        <p className="muted">Выберите уникальное имя и пароль. Зарплату и уведомления можно настроить сейчас.</p>
        <UserForm onSubmit={handleSubmit} submitting={submitting} error={error} />
        <p className="small">Уже есть аккаунт? <Link to="/login">Войти</Link></p>
      </section>
    </main>
  );
}
