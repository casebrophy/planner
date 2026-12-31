import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'
import { resolve } from 'path'

export default defineConfig(({ mode }) => ({
  plugins: [vue(), tailwindcss()],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        // An <audio> element can't send the key itself. In production the frontend server adds it.
        headers: { 'X-API-Key': loadEnv(mode, __dirname, 'VITE_').VITE_API_KEY ?? '' },
      },
    },
  },
}))
