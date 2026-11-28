import axios from 'axios';

const api = axios.create({
    baseURL: import.meta.env.VITE_API_URL || '/api',
    headers: { 'Content-Type': 'application/json' },
});

// Сюда добавить Authorization, когда появится Telegram-auth:

// export function extractError(err) {
//   const data = err?.response?.data;
//   if (!data) return err.message || 'Не удалось выполнить запрос';
//   if (typeof data === 'string') return data;
//   if (data.message) return data.message;
//   if (data.error) return data.error;
//   if (data.errors) {
//     const first = Object.values(data.errors)[0];
//     return Array.isArray(first) ? first[0] : String(first);
//   }
//   return 'Ошибка запроса';
// }

export function extractError(err) {
  const data = err?.response?.data;
  if (!data) return err.message || 'Не удалось выполнить запрос';

  // Если сервер вернул строку — возвращаем её
  if (typeof data === 'string') return data;

  // Если ошибка в формате { error: { code, message } } — достаём message
  if (data.error && typeof data.error === 'object') {
    if (data.error.message) return data.error.message;
    if (data.error.code) return data.error.code;
  }

  // Если ошибка в формате { message: "..." }
  if (data.message) return data.message;

  // Если сервер вернул { error: "строка" }
  if (typeof data.error === 'string') return data.error;

  // Если сервер вернул { errors: { field: ["..."] } }
  if (data.errors) {
    const first = Object.values(data.errors)[0];
    if (Array.isArray(first)) return first[0];
    if (typeof first === 'string') return first;
  }

  // Крайний случай: сериализуем объект в строку, чтобы React не упал
  try {
    return JSON.stringify(data);
  } catch {
    return 'Ошибка запроса';
  }
}

export default api;