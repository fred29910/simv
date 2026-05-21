import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  build: {
    // Output to backend's static directory for Gin to serve
    outDir: '../backend/static',
    emptyOutDir: true,
    // Single JS bundle for React Islands
    rollupOptions: {
      output: {
        entryFileNames: 'react-islands.js',
        chunkFileNames: 'react-islands-[hash].js',
        assetFileNames: 'react-islands-[hash][extname]',
      },
    },
  },
  server: {
    port: 5173,
    // Proxy API calls to Gin backend during development
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
