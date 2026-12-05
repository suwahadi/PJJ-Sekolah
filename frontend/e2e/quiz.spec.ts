import { expect, test } from "@playwright/test";

import { seed, signIn } from "./support/fixtures.ts";
import { t } from "./support/messages.ts";

const answers: Record<string, string> = {
  "Nilai x dari 2x + 4 = 10 adalah ...": "3",
  "Hasil dari -8 + 5 adalah ...": "-3",
};

test("student takes a quiz, triggers the exam guard, and submits", async ({ page }) => {
  const { quizId, student } = seed();
  const leaked: string[] = [];
  page.on("response", async (response) => {
    if (response.url().includes("/api/v1/attempts/") && response.request().method() === "GET") {
      const body = await response.text().catch(() => "");
      if (/is_correct|correct_option/.test(body)) {
        leaked.push(response.url());
      }
    }
  });

  await signIn(page, student.nisn);
  await page.goto(`/quizzes/${quizId}`);
  await page.getByRole("button", { name: t("quiz.start") }).click();
  await expect(page).toHaveURL(/\/attempts\//);

  for (let index = 0; index < 2; index += 1) {
    const heading = page.getByRole("heading", { level: 2 }).filter({ hasText: /\.\.\.$/ });
    const question = (await heading.innerText()).trim();
    const expected = answers[question];
    expect(expected, question).toBeDefined();
    await page
      .getByRole("radio")
      .filter({ has: page.locator("span.whitespace-pre-line", { hasText: new RegExp(`^${expected}$`) }) })
      .click();
    await expect(page.getByText(t("quiz.saved_at", { time: "" }).trim()).first()).toBeVisible();
    if (index === 0) {
      await page.evaluate(() => window.dispatchEvent(new Event("blur")));
      await expect(page.getByText(t("exam.violation_warning", { count: 1, limit: 3 }))).toBeVisible();
      await page
        .getByRole("button", { name: t("quiz.next") })
        .last()
        .click();
    }
  }

  await page
    .getByRole("button", { name: t("quiz.submit") })
    .last()
    .click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: t("quiz.submit") })
    .click();
  await expect(page.getByRole("heading", { name: t("quiz.submitted_title") })).toBeVisible();
  await expect(page.getByText("100", { exact: true }).first()).toBeVisible();
  expect(leaked).toEqual([]);
});

test("exam guard locks an attempt at the violation limit", async ({ page }) => {
  const { strictQuizId, student } = seed();
  await signIn(page, student.nisn);
  await page.goto(`/quizzes/${strictQuizId}`);
  await page.getByRole("button", { name: t("quiz.start") }).click();
  await expect(page.getByRole("radio").first()).toBeVisible();
  await page.evaluate(() => window.dispatchEvent(new Event("blur")));
  await expect(page.getByRole("heading", { name: t("exam.locked") })).toBeVisible();
});

test("answers given offline are queued and sent when the signal returns", async ({ page, context }) => {
  const { offlineQuizId, student } = seed();
  await signIn(page, student.nisn);
  await page.goto(`/quizzes/${offlineQuizId}`);
  await page.getByRole("button", { name: t("quiz.start") }).click();
  await expect(page.getByRole("radio").first()).toBeVisible();

  await context.setOffline(true);
  await page.evaluate(() => window.dispatchEvent(new Event("offline")));
  await expect(page.getByText(t("exam.offline_saved"))).toBeVisible();
  await page.getByRole("radio").first().click();
  await expect(page.getByText(t("exam.pending_answers", { count: 1 }))).toBeVisible();

  await context.setOffline(false);
  await page.evaluate(() => window.dispatchEvent(new Event("online")));
  await expect(page.getByText(t("exam.pending_answers", { count: 1 }))).toBeHidden({ timeout: 20_000 });
  await expect(page.getByText(t("quiz.saved_at", { time: "" }).trim()).first()).toBeVisible();

  await page.reload();
  await expect(page.getByRole("radio", { checked: true })).toHaveCount(1);
});
