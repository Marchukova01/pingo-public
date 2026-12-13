import api from './client';

export const getAnalytics = (from, to) =>
  api.get('/analytics', { params: { from, to } }).then((response) => response.data);

export const excludePayment = (subscriptionId, scheduledOn) =>
  api.put(`/analytics/exclusions/${encodeURIComponent(subscriptionId)}/${encodeURIComponent(scheduledOn)}`);

export const restorePayment = (subscriptionId, scheduledOn) =>
  api.delete(`/analytics/exclusions/${encodeURIComponent(subscriptionId)}/${encodeURIComponent(scheduledOn)}`);
