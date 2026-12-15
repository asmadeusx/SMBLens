import { defineConfig } from 'vite'

export default defineConfig({
  server: {
    // Wails dev обращается к Vite через псевдо-хост wails.localhost;
    // Vite 6 по умолчанию отбивает неизвестные Host (CVE-2024-45491).
    // Зашиваем явно — чтобы работало у любого, кто клонирует репо.
    allowedHosts: ['wails.localhost', 'localhost', '127.0.0.1']
  },
  build: { outDir: 'dist', emptyOutDir: false }
})