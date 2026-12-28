import { enterLab, expect, HARVESTER, labLink, PLAYER, Terminal, test } from "./lab";

test("nothing opens without the lab link", async ({ page }) => {
  for (const path of ["/", "/terminal/", "/api/state", "/static/player.js", "/files/healthz", "/enter?t=wrong"])
    expect((await page.request.get(PLAYER + path)).status(), path).toBe(401);
  expect((await page.request.get(`${HARVESTER}/`)).status()).toBe(401);
  for (const method of ["GET", "PUT"]) {
    const answer = await page.request.fetch(`${PLAYER}/files/file?machine=&root=/etc&path=passwd`, { method, headers: { "X-Rodeo-Player": "1" } });
    expect(answer.status(), `${method} a file`).toBe(401);
  }
});

test("the lab link signs in, for every name of the lab", async ({ page, context }) => {
  await page.goto(labLink());
  await expect(page).toHaveURL(`${PLAYER}/`); // the token is gone from the address
  await expect(page.getByRole("button", { name: "Enter lab" })).toBeVisible();
  const cookie = (await context.cookies()).find((c) => c.name === "rodeo_player");
  expect(cookie).toMatchObject({ secure: true, httpOnly: true, sameSite: "Lax", domain: "127-0-0-1.sslip.io" });
});

test("an ended sign-in says so, and the lab link brings the student back", async ({ page, context }) => {
  await enterLab(page);
  await new Terminal(page).ready();
  await context.clearCookies();
  await expect(page.getByText("Your sign-in has ended.")).toBeVisible();
  await page.goto(labLink());
  await expect(page.getByRole("button", { name: "Check my work" }).first()).toBeEnabled();
  await expect(page.getByText("Your sign-in has ended.")).toBeHidden();
});
