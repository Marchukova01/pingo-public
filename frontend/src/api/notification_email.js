import api from './client';

export const requestVerification = (email, currentPassword) =>
  api.post('/notification-email', { email, currentPassword }).then((response) => response.data);

export const verifyEmail = (code) =>
  api.post('/notification-email/verify', { code }).then((response) => response.data);

export const removeEmail = (currentPassword) =>
  api.delete('/notification-email', { data: { currentPassword } }).then((response) => response.data);
