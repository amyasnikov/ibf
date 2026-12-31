import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';
import { defaultExclude, defineConfig } from 'vitest/config';

export default defineConfig({
  plugins: [react(), tailwindcss()],
  test: {
    exclude: [...defaultExclude, 'e2e/**'],
  },
  server: {
    proxy: {
      '^/api/': {
        target: process.env.IBF_API_PROXY_TARGET ?? 'http://127.0.0.1:8009',
        changeOrigin: true,
      },
    },
  },
});
