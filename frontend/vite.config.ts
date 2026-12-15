import { fileURLToPath, URL } from 'node:url';

import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// In development the frontend calls `/api/...` and Vite proxies it to the Go
// API, which avoids CORS during local development. In production the same
// relative path is served through VITE_API_BASE_URL.
export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
    allowedHosts: ["sb-40y5zc8v8cae.vercel.run"],
  },
});
