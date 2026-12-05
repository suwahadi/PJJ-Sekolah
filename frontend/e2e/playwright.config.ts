import { defineConfig, devices } from "@playwright/test";

const binary = process.env.E2E_BIN ?? "../backend/bin/pjj";
const appOrigin = "http://localhost:4173";
const chromium = process.env.E2E_CHROMIUM_PATH;

export default defineConfig({
  testDir: ".",
  testMatch: "*.spec.ts",
  outputDir: "../test-results/playwright",
  fullyParallel: false,
  workers: 1,
  retries: 0,
  forbidOnly: true,
  reporter: [["list"]],
  timeout: 60_000,
  expect: { timeout: 10_000 },
  globalSetup: "./support/global-setup.ts",
  use: {
    ...devices["Pixel 7"],
    baseURL: appOrigin,
    locale: "id-ID",
    timezoneId: "Asia/Jakarta",
    serviceWorkers: "block",
    ...(chromium ? { launchOptions: { executablePath: chromium } } : {}),
  },
  webServer: [
    {
      command: `${binary} api`,
      url: "http://localhost:8080/api/v1/readyz",
      reuseExistingServer: false,
      timeout: 30_000,
    },
    {
      command: `${binary} worker`,
      wait: { stdout: /worker started/ },
      reuseExistingServer: false,
      timeout: 30_000,
    },
    {
      command: "npx vite preview --port 4173 --strictPort",
      url: appOrigin,
      cwd: "..",
      reuseExistingServer: false,
      timeout: 30_000,
    },
  ],
});
