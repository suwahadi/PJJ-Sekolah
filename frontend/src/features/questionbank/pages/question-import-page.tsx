import { useState } from "react";
import { useNavigate, useParams } from "react-router";

import { errorMessage } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { TextAreaField } from "../../../shared/ui/field";
import { PageHeader } from "../../../shared/ui/layout";
import { Alert, Card, CardTitle } from "../../../shared/ui/surface";
import { useImportQuestions } from "../api/questions";
import { QuestionSummary } from "../components/question-row";

export default function QuestionImportPage() {
  const { subjectId = "" } = useParams();
  const navigate = useNavigate();
  const parse = useImportQuestions(subjectId);
  const commit = useImportQuestions(subjectId);
  const [text, setText] = useState("");
  const back = `/question-bank?subject=${subjectId}`;
  const preview = parse.data;
  const ready = preview && preview.issues.length === 0 && preview.questions.length > 0;

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-col gap-6">
      <PageHeader crumbs={[{ label: t("nav.question_bank"), to: back }]} title={t("question.import_title")} />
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
          {commit.isError && <Alert tone="danger">{errorMessage(commit.error)}</Alert>}
        </Card>
      </div>
      {preview && (
        <Card className="flex flex-col gap-4 p-5">
          <CardTitle icon="layers">
            {t("question.import_preview", { count: preview.questions.length })}
          </CardTitle>
          {preview.issues.length > 0 && (
            <Alert tone="danger">
              <p className="font-bold">{t("question.import_issues", { count: preview.issues.length })}</p>
              <ul className="mt-1 list-disc pl-5">
                {preview.issues.map((issue) => (
                  <li key={`${issue.line}-${issue.field}-${issue.code}`}>
                    {t("question.import_issue_line", { number: issue.number, line: issue.line })}{" "}
                    {issue.message}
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
          <Button
            variant="primary"
            icon="check"
            disabled={!ready || commit.isPending}
            onClick={() => commit.mutate({ text, commit: true }, { onSuccess: () => void navigate(back) })}
            className="w-full sm:w-auto sm:self-end"
          >
            {t("question.import_save", { count: preview.questions.length })}
          </Button>
        </Card>
      )}
    </div>
  );
}
