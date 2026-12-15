import { defineConfig } from 'vite'

export default defineConfig({
  server: {
    allowedHosts: ['wails.localhost', 'localhost', '127.0.0.1']
  },
  build: { 
    outDir: 'dist', 
    emptyOutDir: false 
  },
  // Vite по умолчанию ищет public/ в корне проекта.
  // У нас иконки в frontend/ico/, поэтому указываем явно.
  publicDir: 'ico'
})