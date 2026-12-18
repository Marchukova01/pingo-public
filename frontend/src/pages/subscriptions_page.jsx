import { useCallback, useEffect, useMemo, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import * as subsApi from '../api/subscriptions.js';
import { extractError } from '../api/client.js';
import { toArray } from '../utils/normalize.js';
import { useCurrentUser } from '../context/current_user_context.jsx';
import SubscriptionForm from '../components/subscription_form.jsx';
import SubscriptionCard from '../components/subscription_card.jsx';

export default function SubscriptionsPage() {
  const { user } = useCurrentUser();
  const location = useLocation();

  const [allSubs, setAllSubs] = useState([]);
  const [loading, setLoading] = useState(true);
  const [listError, setListError] = useState('');

  const [showForm, setShowForm] = useState(
    () => Boolean(location.state?.showForm)
  );
  const [initialStartDate, setInitialStartDate] = useState(
    () => location.state?.initialStartDate ?? null
  );

  // for return to calendar page
  const navigate = useNavigate();
  const returnTo = location.state?.returnTo ?? null;
  const returnSelectedDay = location.state?.returnSelectedDay ?? null;

  const [submitting, setSubmitting] = useState(false);
  const [formError, setFormError] = useState('');

  const [deletingId, setDeletingId] = useState(null);

  const load = useCallback(async () => {
    if (!user) return;
    setLoading(true);
    setListError('');
    try {
      const data = await subsApi.listSubscriptions({ userId: user.id });
      setAllSubs(toArray(data));
    } catch (err) {
      setListError(extractError(err));
    } finally {
      setLoading(false);
    }
  }, [user]);

  useEffect(() => { load(); }, [load]);

  const subs = useMemo(() => {
    if (!user) return [];
    return allSubs.filter((s) => String(s.userId) === String(user.id));
  }, [allSubs, user]);

  const defaultRemainder = useMemo(() => {
    const n = user?.userNotifications || {};
    return {
      remainderOn: n.notifsEnableDefault ?? true,
      remainderDaysInAdvance: n.notifsDaysInAdvance ?? 3,
    };
  }, [user]);

  const closeForm = () => {
    if (submitting) return;
    setShowForm(false);
    setInitialStartDate(null);
    setFormError('');
  };

  const handleCreate = async (payload) => {
    setSubmitting(true);
    setFormError('');
    try {
      const created = await subsApi.createSubscription(payload);

      if (created?.id != null) {
        setAllSubs((prev) => [created, ...prev]);
      } else if (!returnTo) {
        await load();
      }

      closeForm();

      // return to calendar page
      if (returnTo) {
        navigate(returnTo, {
          replace: true,
          state: returnSelectedDay ? { selectedDay: returnSelectedDay } : undefined,
        });
      }

      return true;
    } catch (err) {
      setFormError(extractError(err));
      return false;
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (sub) => {
    if (!window.confirm(`Удалить подписку «${sub.subName}»?`)) return;
    setDeletingId(sub.id);
    try {
      await subsApi.removeSubscription(sub.id);
      setAllSubs((prev) => prev.filter((s) => s.id !== sub.id));
    } catch (err) {
      alert(extractError(err));
    } finally {
      setDeletingId(null);
    }
  };

  if (!user) return null;

  return (
    <section>
      <div className="page-head">
        <h1>Мои подписки</h1>
          <div className="toolbar-inline">
            {!showForm && (
              <button className="btn btn-primary" onClick={() => setShowForm(true)}>
                + Новая подписка
              </button>
            )}
            <button className="btn" onClick={load} disabled={loading}>
              {loading ? 'Обновление…' : 'Обновить'}
            </button>
          </div>
      </div>

      {showForm && (
        <div className="panel fade-in">
          <h2>Новая подписка</h2>
          <SubscriptionForm
            userId={user.id}
            defaultRemainder={defaultRemainder}
            initialStartDate={initialStartDate}
            onSubmit={handleCreate}
            onCancel={closeForm}
            submitting={submitting}
            error={formError}
          />
        </div>
      )}

      <div className="stats">
        <div className="stat">
          <div className="stat-label">Подписок</div>
          <div className="stat-value">{subs.length}</div>
        </div>
      </div>

      {listError && <div className="alert alert-error">{listError}</div>}

      {loading ? (
        <div className="loader">Загрузка…</div>
      ) : subs.length === 0 ? (
        <div className="empty">Пока нет подписок. Добавьте первую через форму выше.</div>
      ) : (
        <div className="grid">
          {subs.map((s) => (
            <SubscriptionCard
              key={s.id}
              subscription={s}
              onDelete={handleDelete}
              deleting={deletingId === s.id}
            />
          ))}
        </div>
      )}
    </section>
  );
}