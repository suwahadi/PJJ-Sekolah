import { useState } from "react";
import { useNavigate, useParams } from "react-router";

import type { AntiCheat, Classroom, Difficulty, Quiz } from "../../../shared/api/types";
import { fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { QueryView } from "../../../shared/ui/feedback";
import { CheckboxField, SelectField, TextAreaField, TextField } from "../../../shared/ui/field";
import { DateTimeField, FormCard, FormSection, numberOrUndefined, splitList } from "../../../shared/ui/form";
import { PageHeader } from "../../../shared/ui/layout";
import { useClassroom } from "../../classroom/api/classrooms";
import { useQuestionTags } from "../../questionbank/api/questions";
import { DIFFICULTIES, difficultyLabel } from "../../questionbank/components/labels";
import { useQuiz, useSaveQuiz } from "../api/quizzes";
import { QuestionPicker } from "../components/question-picker";

interface RuleDraft {
  key: string;
  difficulty: Difficulty;
  tags: string;
  count: string;
}

interface AntiCheatDraft {
  violationLimit: string;
  requireFullscreen: boolean;
  watermark: boolean;
  blockCopy: boolean;
  countDevtools: boolean;
}

function antiCheatDraft(value?: AntiCheat): AntiCheatDraft {
  return {
    violationLimit: value ? String(value.violation_limit) : "",
    requireFullscreen: value?.require_fullscreen ?? false,
    watermark: value?.watermark ?? false,
    blockCopy: value?.block_copy ?? false,
    countDevtools: value?.count_devtools ?? false,
  };
}

function QuizForm({ classroom, quiz }: { classroom: Classroom; quiz?: Quiz }) {
  const navigate = useNavigate();
  const save = useSaveQuiz(classroom.id, quiz?.id);
  const tags = useQuestionTags(classroom.subject_id);
  const [title, setTitle] = useState(quiz?.title ?? "");
  const [instructions, setInstructions] = useState(quiz?.instructions ?? "");
  const [opensAt, setOpensAt] = useState(quiz?.opens_at ?? "");
  const [closesAt, setClosesAt] = useState(quiz?.closes_at ?? "");
  const [duration, setDuration] = useState(quiz ? String(quiz.duration_minutes) : "");
  const [maxAttempts, setMaxAttempts] = useState(quiz ? String(quiz.max_attempts) : "");
  const [shuffleQuestions, setShuffleQuestions] = useState(quiz?.shuffle_questions ?? false);
  const [shuffleOptions, setShuffleOptions] = useState(quiz?.shuffle_options ?? false);
  const [showScore, setShowScore] = useState(quiz?.show_score ?? false);
  const [showReview, setShowReview] = useState(quiz?.show_review ?? false);
  const [mode, setMode] = useState<"manual" | "package">(quiz?.selection_mode ?? "manual");
  const [questionIds, setQuestionIds] = useState<string[]>(quiz?.question_ids ?? []);
  const [rules, setRules] = useState<RuleDraft[]>(
    quiz?.package_rules?.map((rule) => ({
      key: crypto.randomUUID(),
      difficulty: rule.difficulty,
      tags: (rule.tags ?? []).join(", "),
      count: String(rule.count),
    })) ?? [{ key: crypto.randomUUID(), difficulty: "medium", tags: "", count: "" }],
  );
  const [customGuard, setCustomGuard] = useState(Boolean(quiz));
  const [guard, setGuard] = useState<AntiCheatDraft>(() => antiCheatDraft(quiz?.anti_cheat));
  const [status, setStatus] = useState<"draft" | "published">(quiz?.status ?? "draft");
  const error = save.error;
  const back = quiz ? `/quizzes/${quiz.id}` : `/classrooms/${classroom.id}/quizzes`;

  const updateRule = (key: string, change: Partial<RuleDraft>) =>
    setRules((current) => current.map((rule) => (rule.key === key ? { ...rule, ...change } : rule)));

  const submit = () => {
    const limit = numberOrUndefined(guard.violationLimit);
    save.mutate(
      {
        title: title.trim(),
        instructions: instructions.trim(),
        opens_at: opensAt,
        closes_at: closesAt,
        duration_minutes: numberOrUndefined(duration) ?? 0,
        max_attempts: numberOrUndefined(maxAttempts) ?? 0,
        shuffle_questions: shuffleQuestions,
        shuffle_options: shuffleOptions,
        show_score: showScore,
        show_review: showReview,
        selection_mode: mode,
        status,
        ...(mode === "manual"
          ? { question_ids: questionIds }
          : {
              package_rules: rules.map((rule) => ({
                difficulty: rule.difficulty,
                tags: splitList(rule.tags),
                count: numberOrUndefined(rule.count) ?? 0,
              })),
            }),
        ...(customGuard
          ? {
              anti_cheat: {
                ...(limit !== undefined ? { violation_limit: limit } : {}),
                require_fullscreen: guard.requireFullscreen,
                watermark: guard.watermark,
                block_copy: guard.blockCopy,
                count_devtools: guard.countDevtools,
              },
            }
          : {}),
      },
      { onSuccess: (saved) => void navigate(`/quizzes/${saved.id}`) },
    );
  };

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
      <PageHeader
        crumbs={[
          { label: t("nav.classrooms"), to: "/classrooms" },
          {
            label: `${classroom.subject_name} · ${classroom.class_name}`,
            to: `/classrooms/${classroom.id}/quizzes`,
          },
        ]}
        title={quiz ? t("quiz.edit_title") : t("quiz.create_title")}
      />
      <FormCard
        onSubmit={submit}
        error={error}
        pending={save.isPending}
        submitLabel={t("ui.save")}
        onCancel={() => void navigate(back)}
      >
        <FormSection title={t("quiz.section_info")}>
          <TextField
            label={t("quiz.title_label")}
            value={title}
            onChange={(event) => setTitle(event.target.value)}
            required
            error={fieldError(error, "title")}
          />
          <TextAreaField
            label={t("quiz.instructions_label")}
            value={instructions}
            onChange={(event) => setInstructions(event.target.value)}
            rows={3}
            error={fieldError(error, "instructions")}
          />
        </FormSection>
        <FormSection title={t("quiz.section_time")}>
          <div className="grid gap-4 sm:grid-cols-2">
            <DateTimeField
              label={t("quiz.opens_at")}
              value={opensAt}
              onChange={setOpensAt}
              required
              error={fieldError(error, "opens_at")}
            />
            <DateTimeField
              label={t("quiz.closes_at")}
              value={closesAt}
              onChange={setClosesAt}
              required
              error={fieldError(error, "closes_at")}
            />
            <TextField
              label={t("quiz.duration_label")}
              inputMode="numeric"
              value={duration}
              onChange={(event) => setDuration(event.target.value)}
              required
              error={fieldError(error, "duration_minutes")}
            />
            <TextField
              label={t("quiz.max_attempts_label")}
              inputMode="numeric"
              value={maxAttempts}
              onChange={(event) => setMaxAttempts(event.target.value)}
              required
              error={fieldError(error, "max_attempts")}
            />
          </div>
        </FormSection>
        <FormSection title={t("quiz.section_questions")}>
          <div role="radiogroup" aria-label={t("quiz.selection_mode")} className="grid gap-3 sm:grid-cols-2">
            {(["manual", "package"] as const).map((value) => (
              <label
                key={value}
                className="flex cursor-pointer items-start gap-3 rounded-xl border border-line bg-white p-4 has-[:checked]:border-brand has-[:checked]:bg-brand-soft"
              >
                <input
                  type="radio"
                  name="selection-mode"
                  checked={mode === value}
                  onChange={() => setMode(value)}
                  className="mt-1 size-5 accent-[var(--brand-primary)]"
                />
                <span className="flex flex-col">
                  <span className="font-bold">
                    {t(value === "manual" ? "quiz.mode_manual" : "quiz.mode_package")}
                  </span>
                  <span className="text-sm text-muted">
                    {t(value === "manual" ? "quiz.mode_manual_hint" : "quiz.mode_package_hint")}
                  </span>
                </span>
              </label>
            ))}
          </div>
          {fieldError(error, mode === "manual" ? "question_ids" : "package_rules") && (
            <p className="text-sm font-semibold text-danger">
              {fieldError(error, mode === "manual" ? "question_ids" : "package_rules")}
            </p>
          )}
          {mode === "manual" ? (
            <QuestionPicker
              subjectId={classroom.subject_id}
              selected={questionIds}
              onChange={setQuestionIds}
            />
          ) : (
            <div className="flex flex-col gap-3">
              {rules.map((rule) => (
                <div
                  key={rule.key}
                  className="grid gap-3 rounded-xl border border-line bg-white p-3 sm:grid-cols-[1fr_2fr_100px_auto] sm:items-end"
                >
                  <SelectField
                    label={t("question.difficulty")}
                    value={rule.difficulty}
                    onChange={(event) =>
                      updateRule(rule.key, { difficulty: event.target.value as Difficulty })
                    }
                  >
                    {DIFFICULTIES.map((level) => (
                      <option key={level} value={level}>
                        {t(difficultyLabel[level])}
                      </option>
                    ))}
                  </SelectField>
                  <TextField
                    label={t("question.tags")}
                    value={rule.tags}
                    onChange={(event) => updateRule(rule.key, { tags: event.target.value })}
                    list="quiz-tag-options"
                  />
                  <TextField
                    label={t("quiz.rule_count")}
                    inputMode="numeric"
                    value={rule.count}
                    onChange={(event) => updateRule(rule.key, { count: event.target.value })}
                  />
                  <Button
                    variant="ghost"
                    icon="trash"
                    aria-label={t("quiz.remove_rule")}
                    disabled={rules.length === 1}
                    onClick={() => setRules((current) => current.filter((item) => item.key !== rule.key))}
                  />
                </div>
              ))}
              <datalist id="quiz-tag-options">
                {(tags.data ?? []).map((tag) => (
                  <option key={tag} value={tag} />
                ))}
              </datalist>
              <Button
                icon="plus"
                className="self-start"
                onClick={() =>
                  setRules((current) => [
                    ...current,
                    { key: crypto.randomUUID(), difficulty: "medium", tags: "", count: "" },
                  ])
                }
              >
                {t("quiz.add_rule")}
              </Button>
            </div>
          )}
          <div className="grid gap-2 sm:grid-cols-2">
            <CheckboxField
              label={t("quiz.shuffle_questions")}
              checked={shuffleQuestions}
              onChange={(event) => setShuffleQuestions(event.target.checked)}
            />
            <CheckboxField
              label={t("quiz.shuffle_options")}
              checked={shuffleOptions}
              onChange={(event) => setShuffleOptions(event.target.checked)}
            />
            <CheckboxField
              label={t("quiz.show_score")}
              checked={showScore}
              onChange={(event) => setShowScore(event.target.checked)}
            />
            <CheckboxField
              label={t("quiz.show_review")}
              checked={showReview}
              onChange={(event) => setShowReview(event.target.checked)}
            />
          </div>
        </FormSection>
        <FormSection title={t("quiz.section_guard")}>
          <CheckboxField
            label={t("quiz.custom_guard")}
            checked={customGuard}
            onChange={(event) => setCustomGuard(event.target.checked)}
          />
          {!customGuard && <p className="text-sm text-muted">{t("quiz.default_guard_hint")}</p>}
          {customGuard && (
            <div className="flex flex-col gap-3">
              <TextField
                label={t("quiz.violation_limit_label")}
                inputMode="numeric"
                value={guard.violationLimit}
                onChange={(event) => setGuard({ ...guard, violationLimit: event.target.value })}
                hint={t("quiz.violation_limit_hint")}
                error={fieldError(error, "anti_cheat.violation_limit")}
                wrapperClassName="max-w-xs"
              />
              <CheckboxField
                label={t("quiz.rule_fullscreen")}
                checked={guard.requireFullscreen}
                onChange={(event) => setGuard({ ...guard, requireFullscreen: event.target.checked })}
              />
              <CheckboxField
                label={t("quiz.guard_watermark")}
                checked={guard.watermark}
                onChange={(event) => setGuard({ ...guard, watermark: event.target.checked })}
              />
              <CheckboxField
                label={t("quiz.rule_copy")}
                checked={guard.blockCopy}
                onChange={(event) => setGuard({ ...guard, blockCopy: event.target.checked })}
              />
              <CheckboxField
                label={t("quiz.guard_devtools")}
                checked={guard.countDevtools}
                onChange={(event) => setGuard({ ...guard, countDevtools: event.target.checked })}
              />
            </div>
          )}
        </FormSection>
        <FormSection title={t("publish.section")}>
          <SelectField
            label={t("quiz.status_label")}
            value={status}
            onChange={(event) => setStatus(event.target.value as "draft" | "published")}
            hint={t("quiz.status_hint")}
            wrapperClassName="max-w-xs"
          >
            <option value="draft">{t("publish.draft")}</option>
            <option value="published">{t("publish.publish")}</option>
          </SelectField>
        </FormSection>
      </FormCard>
    </div>
  );
}

export default function QuizFormPage() {
  const { classroomId = "", quizId = "" } = useParams();
  const quiz = useQuiz(quizId);
  const classroom = useClassroom(classroomId || quiz.data?.classroom_id || "");
  if (quizId) {
    return (
      <QueryView query={quiz}>
        {(data) => (
          <QueryView query={classroom}>{(room) => <QuizForm classroom={room} quiz={data} />}</QueryView>
        )}
      </QueryView>
    );
  }
  return <QueryView query={classroom}>{(room) => <QuizForm classroom={room} />}</QueryView>;
}
