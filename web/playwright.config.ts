import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "e2e",
  fullyParallel: true,
  workers: process.env["CI"] ? 2 : 6,
  forbidOnly: !!process.env["CI"],
  retries: 0,
  timeout: 30_000,
  expect: { timeout: 7_000 },
  reporter: process.env["CI"] ? [["list"], ["html", { open: "never" }]] : "list",
  use: { ...devices["Desktop Chrome"], actionTimeout: 7_000, viewport: { width: 1440, height: 900 }, trace: "retain-on-failure" },
});
