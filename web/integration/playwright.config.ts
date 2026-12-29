import { defineConfig, devices } from "@playwright/test";

// Run by run.sh, which starts the services. There is one lab, so one test at a time.
export default defineConfig({
  testDir: ".",
  outputDir: `${process.env["OUT"]}/results`,
  workers: 1,
  fullyParallel: true, // lets run.sh divide single tests, not whole files, over its labs
  forbidOnly: !!process.env["CI"],
  retries: 0,
  timeout: 60_000,
  expect: { timeout: 10_000 },
  reporter: "list",
  use: {
    ...devices["Desktop Chrome"],
    actionTimeout: 10_000,
    viewport: { width: 1440, height: 900 },
    ignoreHTTPSErrors: true, // the front door's own certificate authority
    trace: "retain-on-failure",
  },
});
