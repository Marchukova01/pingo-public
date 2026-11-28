import api from './client';

export const getUser = (id) =>
    api.get(`/users/${id}`).then((r) => r.data);

export const createUser = (data) =>
    api.post('/users', data).then((r) => r.data);
  
export const removeUser = (id) =>
    api.delete(`/users/${id}`).then((r) => r.data);