import { useState } from "react";
import { useNavigate, useParams } from "react-router";

import type { Difficulty, Question, QuestionType } from "../../../shared/api/types";
import { fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { QueryView } from "../../../shared/ui/feedback";
import { SelectField, TextAreaField, TextField } from "../../../shared/ui/field";
import { FormCard, FormSection, numberOrUndefined, splitList } from "../../../shared/ui/form";
import { PageHeader } from "../../../shared/ui/layout";
import { optionKey } from "../../quiz/components/question-view";
import { useQuestion, useSaveQuestion } from "../api/questions";
import { DIFFICULTIES, difficultyLabel } from "../components/labels";
import { MediaField } from "../components/media-field";

interface OptionDraft {
  key: string;
  body: string;
  media: string | null;
  correct: boolean;
}

const MIN_OPTIONS = 2;
const MAX_OPTIONS = 6;

function draftOptions(question?: Question): OptionDraft[] {
  if (question && question.options.length > 0) {
    return question.options.map((option) => ({
      key: crypto.randomUUID(),
      body: option.body,
      media: option.media_file_id,
      correct: option.is_correct,
    }));
  }
  return Array.from({ length: 4 }, (_, index) => ({
    key: crypto.randomUUID(),
    body: "",
    media: null,
    correct: index === 0,
  }));
}

function QuestionForm({ subjectId, question }: { subjectId: string; question?: Question }) {
  const navigate = useNavigate();
  const save = useSaveQuestion(subjectId, question?.id);
  const [type, setType] = useState<QuestionType>(question?.type ?? "mcq");
  const [difficulty, setDifficulty] = useState<Difficulty>(question?.difficulty ?? "medium");
  const [body, setBody] = useState(question?.body ?? "");
  const [media, setMedia] = useState<string | null>(question?.media_file_id ?? null);
  const [explanation, setExplanation] = useState(question?.explanation ?? "");
  const [weight, setWeight] = useState(question ? String(question.weight) : "");
  const [tags, setTags] = useState(question?.tags.join(", ") ?? "");
  const [options, setOptions] = useState<OptionDraft[]>(() => draftOptions(question));
  const error = save.error;
  const back = `/question-bank?subject=${subjectId}`;

  const updateOption = (key: string, change: Partial<OptionDraft>) =>
    setOptions((current) =>
      current.map((option) => (option.key === key ? { ...option, ...change } : option)),
    );
  const markCorrect = (key: string) =>
    setOptions((current) => current.map((option) => ({ ...option, correct: option.key === key })));

  const submit = () =>
    save.mutate(
      {
        type,
        difficulty,
        body: body.trim(),
        media_file_id: media,
        explanation: explanation.trim(),
        weight: numberOrUndefined(weight) ?? 0,
        tags: splitList(tags),
        ...(type === "mcq"
          ? {
              options: options.map((option) => ({
                body: option.body.trim(),
                media_file_id: option.media,
                is_correct: option.correct,
              })),
            }
          : {}),
      },
      { onSuccess: () => void navigate(back) },
    );

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
      <PageHeader
        crumbs={[{ label: t("nav.question_bank"), to: back }]}
        title={question ? t("question.edit_title") : t("question.create")}
      />
      <FormCard
        onSubmit={submit}
        error={error}
        pending={save.isPending}
        submitLabel={t("ui.save")}
        onCancel={() => void navigate(back)}
      >
        <FormSection title={t("question.section_question")}>
          <div className="grid gap-4 sm:grid-cols-3">
            <SelectField
              label={t("question.type")}
              value={type}
              onChange={(event) => setType(event.target.value as QuestionType)}
            >
              <option value="mcq">{t("quiz.type_mcq")}</option>
              <option value="essay">{t("quiz.type_essay")}</option>
            </SelectField>
            <SelectField
              label={t("question.difficulty")}
              value={difficulty}
              onChange={(event) => setDifficulty(event.target.value as Difficulty)}
            >
              {DIFFICULTIES.map((level) => (
                <option key={level} value={level}>
                  {t(difficultyLabel[level])}
                </option>
              ))}
            </SelectField>
            <TextField
              label={t("question.weight")}
              inputMode="numeric"
              value={weight}
              onChange={(event) => setWeight(event.target.value)}
              required
              error={fieldError(error, "weight")}
            />
          </div>
          <TextAreaField
            label={t("question.body")}
            value={body}
            onChange={(event) => setBody(event.target.value)}
            rows={5}
            required
            error={fieldError(error, "body")}
          />
          <MediaField label={t("question.media")} value={media} onChange={setMedia} />
        </FormSection>
        {type === "mcq" && (
          <FormSection title={t("question.section_options")}>
            <p className="text-sm text-muted">{t("question.options_hint")}</p>
            {fieldError(error, "options") && (
              <p className="text-sm font-semibold text-danger">{fieldError(error, "options")}</p>
            )}
            <div role="radiogroup" aria-label={t("question.correct_option")} className="flex flex-col gap-3">
              {options.map((option, index) => (
                <div
                  key={option.key}
                  className="flex flex-col gap-3 rounded-xl border border-line bg-white p-3 has-[:checked]:border-ok has-[:checked]:bg-ok-bg"
                >
                  <div className="flex items-start gap-3">
                    <span className="grid size-10 shrink-0 place-items-center rounded-lg bg-subtle font-bold">
                      {optionKey(index)}
                    </span>
                    <TextAreaField
                      label={t("question.option_label", { key: optionKey(index) })}
                      value={option.body}
                      onChange={(event) => updateOption(option.key, { body: event.target.value })}
                      rows={2}
                      wrapperClassName="flex-1"
                    />
                  </div>
                  <div className="flex flex-wrap items-center gap-3 pl-13">
                    <label className="flex min-h-11 cursor-pointer items-center gap-2 font-semibold">
                      <input
                        type="radio"
                        name="correct-option"
                        checked={option.correct}
                        onChange={() => markCorrect(option.key)}
                        className="size-5 accent-[var(--brand-primary)]"
                      />
                      {t("question.correct_option")}
                    </label>
                    {options.length > MIN_OPTIONS && (
                      <Button
                        size="sm"
                        variant="ghost"
                        icon="trash"
                        onClick={() =>
                          setOptions((current) => current.filter((item) => item.key !== option.key))
                        }
                      >
                        {t("question.remove_option")}
                      </Button>
                    )}
                  </div>
                  <details className="pl-13">
                    <summary className="cursor-pointer text-sm font-semibold text-muted">
                      {t("question.option_media")}
                    </summary>
                    <div className="mt-2">
                      <MediaField
                        label={t("quiz.option_image", { key: optionKey(index) })}
                        value={option.media}
                        onChange={(value) => updateOption(option.key, { media: value })}
                      />
                    </div>
                  </details>
                </div>
              ))}
            </div>
            {options.length < MAX_OPTIONS && (
              <Button
                icon="plus"
                className="self-start"
                onClick={() =>
                  setOptions((current) => [
                    ...current,
                    { key: crypto.randomUUID(), body: "", media: null, correct: false },
                  ])
                }
              >
                {t("question.add_option")}
              </Button>
            )}
          </FormSection>
        )}
        <FormSection title={t("question.section_extra")}>
          <TextAreaField
            label={t("quiz.explanation")}
            value={explanation}
            onChange={(event) => setExplanation(event.target.value)}
            rows={3}
            hint={t("question.explanation_hint")}
            error={fieldError(error, "explanation")}
          />
          <TextField
            label={t("question.tags")}
            value={tags}
            onChange={(event) => setTags(event.target.value)}
            hint={t("question.tags_hint")}
            error={fieldError(error, "tags")}
          />
        </FormSection>
      </FormCard>
    </div>
  );
}

export default function QuestionFormPage() {
  const { subjectId = "", questionId = "" } = useParams();
  const question = useQuestion(questionId);
  if (!questionId) {
    return <QuestionForm subjectId={subjectId} />;
  }
  return (
    <QueryView query={question}>
      {(data) => <QuestionForm subjectId={data.subject_id ?? subjectId} question={data} />}
    </QueryView>
  );
}
