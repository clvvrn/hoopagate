import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

const api = 'http://127.0.0.1:8000'

export default defineConfig({
    plugins: [vue()],
    build: {
        outDir: '../backend/internal/web/dist',
        emptyOutDir: true,
    },
    server: {
        proxy: {
            '/graphs': api,
            '/healthz': api,
        },
    },
})
