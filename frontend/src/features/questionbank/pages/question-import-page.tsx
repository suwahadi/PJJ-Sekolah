import { useState } from "react";
import { useNavigate, useParams } from "react-router";

import type { QuestionImport } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button, buttonClass } from "../../../shared/ui/button";
import { TextAreaField } from "../../../shared/ui/field";
import { Icon } from "../../../shared/ui/icon";
import { PageHeader, Segmented } from "../../../shared/ui/layout";
import { Alert, Card, CardTitle } from "../../../shared/ui/surface";
import { questionTemplateUrl, useImportQuestions, useImportQuestionsFile } from "../api/questions";
import { QuestionSummary } from "../components/question-row";

type Mode = "text" | "sheet";

function ImportPreview({
  preview,
  pending,
  error,
  onSave,
}: {
  preview: QuestionImport;
  pending: boolean;
  error: unknown;
  onSave: () => void;
}) {
  const ready = preview.issues.length === 0 && preview.questions.length > 0;
  return (
    <Card className="flex flex-col gap-4 p-5">
      <CardTitle icon="layers">{t("question.import_preview", { count: preview.questions.length })}</CardTitle>
      {preview.issues.length > 0 && (
        <Alert tone="danger">
          <p className="font-bold">{t("question.import_issues", { count: preview.issues.length })}</p>
          <ul className="mt-1 list-disc pl-5">
            {preview.issues.map((issue) => (
              <li key={`${issue.line}-${issue.field}-${issue.code}`}>
                {t("question.import_issue_line", { number: issue.number, line: issue.line })} {issue.message}
              </li>
            ))}
          </ul>
        </Alert>
      )}
      <ol className="flex flex-col gap-3">
        {preview.questions.map((question, index) => (
          <li
            key={`${index}-${question.body.slice(0, 20)}`}
            className="rounded-xl border border-line bg-white p-4"
          >
            <QuestionSummary question={question} />
          </li>
        ))}
      </ol>
      {error !== null && error !== undefined && <Alert tone="danger">{errorMessage(error)}</Alert>}
      <Button
        variant="primary"
        icon="check"
        disabled={!ready || pending}
        onClick={onSave}
        className="w-full sm:w-auto sm:self-end"
      >
        {t("question.import_save", { count: preview.questions.length })}
      </Button>
    </Card>
  );
}

function TextImport({ subjectId, onDone }: { subjectId: string; onDone: () => void }) {
  const parse = useImportQuestions(subjectId);
  const commit = useImportQuestions(subjectId);
  const [text, setText] = useState("");
  return (
    <>
      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
        <Card className="flex flex-col gap-4 p-5">
          <CardTitle icon="info">{t("question.import_format_title")}</CardTitle>
          <p className="text-base leading-relaxed whitespace-pre-line text-soft">
            {t("question.import_format")}
          </p>
          <pre className="overflow-x-auto rounded-xl bg-subtle p-4 text-sm leading-relaxed whitespace-pre-wrap">
            {t("question.import_example")}
          </pre>
        </Card>
        <Card className="flex flex-col gap-4 p-5">
          <TextAreaField
            label={t("question.import_text")}
            value={text}
            onChange={(event) => {
              setText(event.target.value);
              parse.reset();
              commit.reset();
            }}
            rows={14}
            className="font-mono text-base"
          />
          <Button
            icon="eye"
            onClick={() => parse.mutate({ text, commit: false })}
            disabled={!text.trim() || parse.isPending}
            className="w-full sm:w-auto sm:self-start"
          >
            {t("question.import_check")}
          </Button>
          {parse.isError && <Alert tone="danger">{errorMessage(parse.error)}</Alert>}
        </Card>
      </div>
      {parse.data && (
        <ImportPreview
          preview={parse.data}
          pending={commit.isPending}
          error={commit.error}
          onSave={() => commit.mutate({ text, commit: true }, { onSuccess: onDone })}
        />
      )}
    </>
  );
}

function SheetImport({ subjectId, onDone }: { subjectId: string; onDone: () => void }) {
  const parse = useImportQuestionsFile(subjectId);
  const commit = useImportQuestionsFile(subjectId);
  const [file, setFile] = useState<File | null>(null);
  const choose = (picked: File | undefined) => {
    if (!picked) {
      return;
    }
    setFile(picked);
    commit.reset();
    parse.mutate({ file: picked, commit: false });
  };
  return (
    <>
      <Card className="flex flex-col gap-5 p-5 md:p-7">
        <ol className="grid gap-5 text-base md:grid-cols-3">
          <li className="flex flex-col gap-2">
            <p className="font-bold">{t("question.import_step_template")}</p>
            <div className="flex flex-wrap gap-2">
              <a
                href={questionTemplateUrl(subjectId, "xlsx")}
                className={buttonClass("secondary", "sm")}
                download
              >
                <Icon name="download" />
                {t("question.import_template_xlsx")}
              </a>
              <a
                href={questionTemplateUrl(subjectId, "csv")}
                className={buttonClass("secondary", "sm")}
                download
              >
                <Icon name="download" />
                {t("question.import_template_csv")}
              </a>
            </div>
          </li>
          <li className="flex flex-col gap-2">
            <p className="font-bold">{t("question.import_step_fill")}</p>
            <p className="text-muted">{t("question.import_sheet_columns")}</p>
          </li>
          <li className="flex flex-col gap-2">
            <p className="font-bold">{t("question.import_step_upload")}</p>
            <label className={buttonClass("primary", "md", "self-start")}>
              <Icon name="upload" />
              {parse.isPending ? t("question.import_checking") : t("question.import_choose_file")}
              <input
                type="file"
                accept=".xlsx,.csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet,text/csv"
                className="sr-only"
                disabled={parse.isPending}
                onChange={(event) => {
                  choose(event.target.files?.[0]);
                  event.target.value = "";
                }}
              />
            </label>
            {file && <p className="text-sm text-muted">{t("question.import_file", { name: file.name })}</p>}
          </li>
        </ol>
        {parse.isError && <Alert tone="danger">{errorMessage(parse.error)}</Alert>}
      </Card>
      {parse.data && file && (
        <ImportPreview
          preview={parse.data}
          pending={commit.isPending}
          error={commit.error}
          onSave={() => commit.mutate({ file, commit: true }, { onSuccess: onDone })}
        />
      )}
    </>
  );
}

export default function QuestionImportPage() {
  const { subjectId = "" } = useParams();
  const navigate = useNavigate();
  const [mode, setMode] = useState<Mode>("sheet");
  const back = `/question-bank?subject=${subjectId}`;
  const done = () => void navigate(back);

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-6">
      <PageHeader crumbs={[{ label: t("nav.question_bank"), to: back }]} title={t("question.import_title")} />
      <Segmented
        label={t("question.import_mode")}
        value={mode}
        onChange={setMode}
        items={[
          { id: "sheet", label: t("question.import_mode_sheet") },
          { id: "text", label: t("question.import_mode_text") },
        ]}
      />
      {mode === "sheet" ? (
        <SheetImport subjectId={subjectId} onDone={done} />
      ) : (
        <TextImport subjectId={subjectId} onDone={done} />
      )}
    </div>
  );
}
