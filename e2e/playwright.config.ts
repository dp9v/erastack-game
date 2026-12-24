import { defineConfig, devices } from '@playwright/test'

const main = 'http://127.0.0.1:8190'

export default defineConfig({
  testDir: 'tests',
  timeout: 60_000,
  fullyParallel: true,
  workers: 2,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [['github'], ['html', { open: 'never' }]] : 'list',
  use: { locale: 'en-GB', trace: 'retain-on-failure' },
  projects: [
    { name: 'desktop', testIgnore: /expiry/, use: { ...devices['Desktop Chrome'], locale: 'en-GB', baseURL: main } },
    { name: 'phone', testIgnore: /expiry/, use: { ...devices['Pixel 7'], locale: 'en-GB', baseURL: main } },
    { name: 'expiry', testMatch: /expiry/, use: { ...devices['Desktop Chrome'], locale: 'en-GB', baseURL: 'http://127.0.0.1:8191' } },
  ],
})
