/// <reference types="vitest/config" />
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react()],
  server: {
    // Em desenvolvimento a API Go roda na 8080; em produção ela mesma serve este build.
    proxy: { '/api': 'http://localhost:8080', '/healthz': 'http://localhost:8080' },
  },
  // Vitest roda só os testes unitários; os de ponta a ponta (e2e/) são do Playwright.
  test: { include: ['src/**/*.test.ts'] },
})
