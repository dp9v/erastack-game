import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  server: { proxy: { '/api': { target: process.env.API_URL ?? 'http://127.0.0.1:8080', ws: true } } },
  test: {
    include: ['src/**/*.test.ts'],
    coverage: {
      // Pages are covered by the end-to-end tests.
      include: ['src/dates.ts', 'src/import.ts', 'src/languages.ts', 'src/sets.ts'],
      reporter: ['text', 'json-summary'],
      thresholds: { statements: 80, branches: 80 },
    },
  },
})
