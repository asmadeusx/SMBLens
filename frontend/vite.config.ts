import { defineConfig } from 'vite'

export default defineConfig({
  server: {
    // Wails dev-сервер обращается к Vite через псевдо-хост wails.localhost;
    // Vite 6 по умолчанию отбивает неизвестные Host. Разрешаем нужные.
    allowedHosts: ['wails.localhost', 'localhost', '127.0.0.1']
  },
  build: { outDir: 'dist', emptyOutDir: false }
})