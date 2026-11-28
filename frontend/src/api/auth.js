import api from './client';

export const getMe = () => api.get('/auth/me').then((r) => r.data);
export const logout = () => api.post('/auth/logout');
export const registerPassword = (data) => api.post('/auth/password/register', data).then((r) => r.data);
export const loginPassword = (data) => api.post('/auth/password/login', data).then((r) => r.data);
export const setupPassword = (data) => api.post('/auth/password/setup', data).then((r) => r.data);
export const beginTelegramLogin = () => {
  window.location.assign('/api/auth/telegram/login');
};
