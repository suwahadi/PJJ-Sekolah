import { expect, type Page } from "@playwright/test";

import { t } from "./messages.ts";

export const PASSWORD = "E2e#Rahasia2026kuat";

export interface Seed {
  classroomId: string;
  assignmentId: string;
  quizId: string;
  strictQuizId: string;
  offlineQuizId: string;
  student: { nisn: string; name: string };
  freshStudent: { nisn: string; password: string };
  teacher: { nip: string };
  className: string;
}

export function seed(): Seed {
  const raw = process.env.E2E_SEED;
  if (!raw) {
    throw new Error("E2E_SEED is not set; global setup did not run");
  }
  return JSON.parse(raw) as Seed;
}

export async function signIn(page: Page, identifier: string, password = PASSWORD): Promise<void> {
  await page.goto("/login");
  await page.getByLabel(t("auth.identifier_label")).fill(identifier);
  await page.getByLabel(t("auth.password_label"), { exact: true }).fill(password);
  await page.getByRole("button", { name: t("auth.login_submit") }).click();
  await expect(page).not.toHaveURL(/\/login$/);
}
