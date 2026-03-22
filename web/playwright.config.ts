import { defineConfig, devices } from "@playwright/test";

// When running against docker compose, the portal is at :13000 and the
// control plane API at :18081. For local dev the portal is at :3000.
// Override via BASE_URL and API_BASE_URL env vars.
const isDocker = !!process.env.DOCKER;

export default defineConfig({
  testDir: "./e2e",
  timeout: 30_000,
  fullyParallel: false, // integration tests run serially (shared DB)
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 0 : 1,
  workers: process.env.CI ? 1 : undefined,
  reporter: process.env.CI ? "list" : "html",

  use: {
    baseURL:
      process.env.BASE_URL || (isDocker ? "http://localhost:13000" : "http://localhost:3000"),
    trace: "on-first-retry",
  },

  projects: [
    {
      name: "chromium",
      use: { ...devices["Desktop Chrome"] },
    },
  ],

  // Only start the dev server when NOT running against docker compose.
  // Docker compose manages the portal process.
  ...(isDocker
    ? {}
    : {
        webServer: {
          command: "pnpm dev",
          port: 3000,
          reuseExistingServer: true,
        },
      }),
});
