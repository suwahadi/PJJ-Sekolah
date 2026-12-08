import { expect, test } from "@playwright/test";

import { PASSWORD, seed, signIn } from "./support/fixtures.ts";
import { t } from "./support/messages.ts";

test("admin imports students from CSV", async ({ page }) => {
  const { className } = seed();
  await signIn(page, "admin", PASSWORD);
  await page.goto("/admin/imports/students");
  const csv = [
    "NISN,Nama Lengkap,Jenis Kelamin,Email,Kelas",
    `0099000001,Rudi Hartono,L,,${className}`,
    `0099000002,Sari Wulandari,P,,${className}`,
  ].join("\n");
  await page.locator('input[type="file"]').setInputFiles({
    name: "siswa.csv",
    mimeType: "text/csv",
    buffer: Buffer.from(csv),
  });
  await page.getByRole("button", { name: t("import.commit", { count: 2 }) }).click();
  await expect(page.getByText(t("import.committed", { count: 2 }))).toBeVisible({ timeout: 30_000 });
});

test("admin runs a backup and sees it succeed", async ({ page }) => {
  await signIn(page, "admin", PASSWORD);
  await page.goto("/admin/system");
  await page.getByRole("button", { name: t("backup.run_now") }).click();
  await expect(page.getByText(t("backup.status_succeeded"), { exact: true }).first()).toBeVisible({
    timeout: 45_000,
  });
  await expect(page.getByRole("link", { name: t("backup.download") }).first()).toBeVisible();
});

test("admin sees audit entries with actor names", async ({ page }) => {
  await signIn(page, "admin", PASSWORD);
  await page.goto("/admin/audit");
  const actor = t("audit.actor_value", { name: "Administrator", role: t("role.admin") });
  await expect(page.getByRole("main").getByText(actor, { exact: false }).first()).toBeVisible();
});
