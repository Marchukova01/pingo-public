import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig(({ mode }) => {
  // loadEnv с пустым префиксом читает ВСЕ переменные из .env
  const env = loadEnv(mode, process.cwd(), '');

  return {
    plugins: [react()],
    server: {
      port: 5173,
      proxy: {
        '/api': {
          // куда проксировать — берём из .env, дефолт localhost
          target: env.API_PROXY_TARGET || 'http://localhost:8080',
          changeOrigin: true,
          // при HTTPS-бэкенде с самоподписанным сертификатом:
          // secure: false,
        },
      },
    },
  };
});
