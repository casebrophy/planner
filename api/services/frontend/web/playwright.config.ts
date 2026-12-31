import { defineConfig, devices } from '@playwright/test'
import { tmpdir } from 'os'
import { join, resolve } from 'path'
import { API_PORT, STAND_INS_URL, WEB_PORT } from './e2e/ports'

const ROOT = resolve(import.meta.dirname, '../../../..')
const API_URL = `http://127.0.0.1:${API_PORT}`
const WEB_URL = `http://localhost:${WEB_PORT}`
const API_KEY = 'e2e'

// The first run compiles the Go programs.
const STARTUP_TIMEOUT_MS = 180_000

export default defineConfig({
  testDir: 'e2e',
  // The tests share one planner, so they take turns.
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: 0,
  reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : 'list',
  use: {
    baseURL: WEB_URL,
    // Matches the timezone the API uses for dates.
    timezoneId: 'America/Denver',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    permissions: ['microphone'],
    launchOptions: {
      // A microphone that plays a beep.
      args: ['--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream'],
    },
  },
  projects: [
    { name: 'desktop', use: devices['Desktop Chrome'] },
    { name: 'phone', use: devices['Pixel 7'] },
  ],
  // Started in this order. The database settings come from the environment, but the
  // database itself is always planner_e2e, which the first program empties.
  webServer: [
    {
      command: 'go run ./api/tooling/e2e',
      cwd: ROOT,
      url: `${STAND_INS_URL}/health`,
      timeout: STARTUP_TIMEOUT_MS,
      env: { PLANNER_STAND_INS_HOST: new URL(STAND_INS_URL).host },
    },
    {
      command: 'go run ./api/services/planner',
      cwd: ROOT,
      url: `${API_URL}/api/v1/readiness`,
      timeout: STARTUP_TIMEOUT_MS,
      env: {
        PLANNER_WEB_API_HOST: new URL(API_URL).host,
        PLANNER_DB_NAME: 'planner_e2e',
        PLANNER_AUTH_API_KEY: API_KEY,
        PLANNER_SMTP_ENABLED: 'false',
        PLANNER_FEATURES_AUTOMATION: 'false',
        PLANNER_FEATURES_SUGGESTIONS: 'true',
        PLANNER_RECORDINGS_DIR: join(tmpdir(), 'planner-e2e-recordings'),
        PLANNER_WHISPER_URL: `${STAND_INS_URL}/whisper`,
        PLANNER_SIDECAR_URL: `${STAND_INS_URL}/sidecar`,
        PLANNER_OLLAMA_ENABLED: 'false',
        PLANNER_DAILY_PLAN_TIMEZONE: 'America/Denver',
      },
    },
    {
      // The same build and server as in production.
      command: `npx vite build && cd "${ROOT}" && go run ./api/services/frontend`,
      cwd: import.meta.dirname,
      url: WEB_URL,
      timeout: STARTUP_TIMEOUT_MS,
      env: {
        VITE_API_BASE_URL: '',
        VITE_API_KEY: '',
        PLANNER_WEB_HOST: `127.0.0.1:${WEB_PORT}`,
        PLANNER_FRONTEND_DIR: resolve(import.meta.dirname, 'dist'),
        PLANNER_FRONTEND_BACKEND: API_URL,
        PLANNER_AUTH_API_KEY: API_KEY,
        PLANNER_AUTH_PASSWORD: '',
      },
    },
  ],
})
