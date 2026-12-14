import { expect, test } from "@playwright/test";

import { API_ORIGIN } from "./support/api.ts";
import { PASSWORD, seed, signIn } from "./support/fixtures.ts";
import { t } from "./support/messages.ts";

test("rejects a wrong password", async ({ page }) => {
  await page.goto("/login");
  await page.getByLabel(t("auth.identifier_label")).fill(seed().student.nisn);
  await page.getByLabel(t("auth.password_label"), { exact: true }).fill("salah-sekali");
  await page.getByRole("button", { name: t("auth.login_submit") }).click();
  await expect(page).toHaveURL(/\/login$/);
  await expect(
    page
      .getByRole("alert")
      .or(page.getByText(/salah|tidak cocok/i))
      .first(),
  ).toBeVisible();
});

test("forces a new account to change its password", async ({ page }) => {
  const { freshStudent } = seed();
  await signIn(page, freshStudent.nisn, freshStudent.password);
  await expect(page).toHaveURL(/\/change-password$/);
  await page.getByLabel(t("auth.current_password_label"), { exact: true }).fill(freshStudent.password);
  await page.getByLabel(t("auth.new_password_label"), { exact: true }).fill(PASSWORD);
  await page.getByLabel(t("auth.confirm_password_label"), { exact: true }).fill(PASSWORD);
  await page.getByRole("button", { name: t("auth.change_password_submit") }).click();
  await expect(page).toHaveURL(/\/$/);
});

test("sets hardened session cookies and API headers", async ({ page, request }) => {
  await signIn(page, seed().student.nisn);
  const cookies = await page.context().cookies();
  const session = cookies.find((cookie) => cookie.httpOnly);
  expect(session).toBeDefined();
  expect(session?.secure).toBe(true);
  expect(session?.sameSite).toBe("Strict");

  const me = await page.request.get("/api/v1/auth/me");
  expect(me.status()).toBe(200);
  expect(me.headers()["x-server-time"]).toBeTruthy();
  expect(me.headers()["x-content-type-options"]).toBe("nosniff");
  expect(me.headers()["cache-control"]).toBe("no-store");

  const forged = await request.post(`${API_ORIGIN}/api/v1/auth/logout`, {
    headers: { Cookie: cookies.map((cookie) => `${cookie.name}=${cookie.value}`).join("; ") },
  });
  expect(forged.status()).toBe(403);
});
