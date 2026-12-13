import api from './client';

export const listSubscriptions = (params) =>
    api.get('/subscriptions', { params }).then((r) => r.data);

export const getSubscription = (id) =>
    api.get(`/subscriptions/${id}`).then((r) => r.data);

export const createSubscription = (data) =>
    api.post('/subscriptions', data).then((r) => r.data);

export const patchSubscription = (id, data) =>
    api.patch(`/subscriptions/${encodeURIComponent(id)}`, data).then((r) => r.data);

export const removeSubscription = (id) =>
    api.delete(`/subscriptions/${id}`).then((r) => r.data);

export const extendManualSubscription = (id, activeUntil) =>
    api.post(`/subscriptions/${encodeURIComponent(id)}/extend`, { activeUntil }).then((r) => r.data);
