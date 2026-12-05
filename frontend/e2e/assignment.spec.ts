import { expect, test } from "@playwright/test";

import { seed, signIn } from "./support/fixtures.ts";
import { t } from "./support/messages.ts";

test("student submits work and the teacher grades it", async ({ browser }) => {
  const { assignmentId, student, teacher } = seed();

  const studentContext = await browser.newContext();
  const studentPage = await studentContext.newPage();
  await signIn(studentPage, student.nisn);
  await studentPage.goto(`/assignments/${assignmentId}`);
  await studentPage.getByLabel(t("assignment.answer_text")).fill("2x + 4 = 10, maka 2x = 6, jadi x = 3.");
  await studentPage.getByRole("button", { name: t("assignment.submit") }).click();
  await expect(studentPage.getByText(t("assignment.sent"))).toBeVisible();

  const teacherContext = await browser.newContext();
  const teacherPage = await teacherContext.newPage();
  await signIn(teacherPage, teacher.nip);
  await teacherPage.goto(`/assignments/${assignmentId}`);
  await teacherPage.getByRole("button", { name: new RegExp(student.name) }).click();
  await teacherPage.getByLabel(t("assignment.score_label", { max: 100 })).fill("88");
  await teacherPage.getByLabel(t("assignment.feedback_label")).fill("Langkahnya rapi.");
  await teacherPage.getByRole("button", { name: t("ui.save"), exact: true }).click();
  await expect(teacherPage.getByRole("dialog")).toBeHidden();
  await expect(teacherPage.getByRole("button", { name: new RegExp(student.name) })).not.toContainText(
    t("assignment.needs_grading"),
  );

  await studentPage.reload();
  await expect(studentPage.getByText("Langkahnya rapi.")).toBeVisible();

  await studentContext.close();
  await teacherContext.close();
});
