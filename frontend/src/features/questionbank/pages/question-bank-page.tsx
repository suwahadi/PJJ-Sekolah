import { useState } from "react";
import { useSearchParams } from "react-router";

import type { Difficulty, Question, QuestionType } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button, ButtonLink, buttonClass } from "../../../shared/ui/button";
import { EmptyState, Loading } from "../../../shared/ui/feedback";
import { FilterBar } from "../../../shared/ui/filter-bar";
import { SelectField, TextField } from "../../../shared/ui/field";
import { Icon } from "../../../shared/ui/icon";
import { ConfirmDialog, PageHeader } from "../../../shared/ui/layout";
import { Alert, Card } from "../../../shared/ui/surface";
import { useMe } from "../../auth/api/auth";
import {
  type QuestionFilter,
  type SheetFormat,
  questionExportUrl,
  useDeleteQuestion,
  useQuestionTags,
  useQuestions,
} from "../api/questions";
import { DIFFICULTIES, difficultyLabel } from "../components/labels";
import { QuestionSummary } from "../components/question-row";
import { useSubjectOptions } from "../components/use-subject-options";

function Filters({
  subjectId,
  filter,
  onChange,
}: {
  subjectId: string;
  filter: QuestionFilter;
  onChange: (filter: QuestionFilter) => void;
}) {
  const tags = useQuestionTags(subjectId);
  const [search, setSearch] = useState(filter.search ?? "");
  const active = [filter.type, filter.difficulty, filter.tag].filter(Boolean).length;
  return (
    <FilterBar
      onSubmit={() => onChange({ ...filter, search: search.trim() })}
      active={active}
      search={
        <TextField
          type="search"
          hideLabel
          label={t("question.search")}
          placeholder={t("question.search")}
          value={search}
          onChange={(event) => setSearch(event.target.value)}
        />
      }
    >
      <SelectField
        label={t("question.type")}
        value={filter.type ?? ""}
        onChange={(event) => onChange({ ...filter, type: event.target.value as QuestionType | "" })}
        wrapperClassName="xl:w-40"
      >
        <option value="">{t("ui.all")}</option>
        <option value="mcq">{t("quiz.type_mcq")}</option>
        <option value="essay">{t("quiz.type_essay")}</option>
      </SelectField>
      <SelectField
        label={t("question.difficulty")}
        value={filter.difficulty ?? ""}
        onChange={(event) => onChange({ ...filter, difficulty: event.target.value as Difficulty | "" })}
        wrapperClassName="xl:w-40"
      >
        <option value="">{t("ui.all")}</option>
        {DIFFICULTIES.map((level) => (
          <option key={level} value={level}>
            {t(difficultyLabel[level])}
          </option>
        ))}
      </SelectField>
      <SelectField
        label={t("question.tag")}
        value={filter.tag ?? ""}
        onChange={(event) => onChange({ ...filter, tag: event.target.value })}
        wrapperClassName="xl:w-40"
      >
        <option value="">{t("ui.all")}</option>
        {(tags.data ?? []).map((tag) => (
          <option key={tag} value={tag}>
            {tag}
          </option>
        ))}
      </SelectField>
    </FilterBar>
  );
}

function ExportMenu({ subjectId, filter }: { subjectId: string; filter: QuestionFilter }) {
  const formats: { id: SheetFormat; label: string }[] = [
    { id: "xlsx", label: t("question.export_xlsx") },
    { id: "csv", label: t("question.export_csv") },
  ];
  return (
    <details className="relative">
      <summary className={buttonClass("secondary", "md", "list-none [&::-webkit-details-marker]:hidden")}>
        <Icon name="download" />
        {t("question.export")}
      </summary>
      <div className="absolute left-0 z-20 mt-2 flex w-52 flex-col gap-1 rounded-xl border border-line bg-surface p-2 shadow-lg sm:right-0 sm:left-auto">
        {formats.map((format) => (
          <a
            key={format.id}
            href={questionExportUrl(subjectId, filter, format.id)}
            download
            onClick={(event) => event.currentTarget.closest("details")?.removeAttribute("open")}
            className="flex min-h-11 items-center gap-2 rounded-lg px-3 text-base font-semibold text-soft hover:bg-subtle"
          >
            <Icon name="download" />
            {format.label}
          </a>
        ))}
      </div>
    </details>
  );
}

function QuestionList({ subjectId, filter }: { subjectId: string; filter: QuestionFilter }) {
  const me = useMe();
  const questions = useQuestions(subjectId, filter);
  const remove = useDeleteQuestion(subjectId);
  const [target, setTarget] = useState<Question | null>(null);
  const user = me.data?.user;
  const canEdit = (question: Question) => user?.role === "admin" || question.owner_id === user?.id;
  const items = questions.data?.pages.flatMap((page) => page.data) ?? [];

  if (questions.isPending) {
    return <Loading />;
  }
  if (questions.isError) {
    return <Alert tone="danger">{errorMessage(questions.error)}</Alert>;
  }
  if (items.length === 0) {
    return <EmptyState icon="layers" title={t("question.empty")} />;
  }
  return (
    <div className="flex flex-col gap-3">
      {items.map((question) => (
        <Card key={question.id} className="flex flex-col gap-3 p-4 sm:flex-row sm:items-start md:p-5">
          <QuestionSummary question={question} />
          {canEdit(question) && question.id && (
            <div className="flex gap-2 sm:flex-col">
              <ButtonLink to={`/questions/${question.id}/edit`} size="sm" icon="edit" className="flex-1">
                {t("ui.edit")}
              </ButtonLink>
              <Button
                size="sm"
                variant="ghost"
                icon="trash"
                className="flex-1"
                onClick={() => setTarget(question)}
              >
                {t("ui.delete")}
              </Button>
            </div>
          )}
        </Card>
      ))}
      {questions.hasNextPage && (
        <Button
          onClick={() => void questions.fetchNextPage()}
          disabled={questions.isFetchingNextPage}
          className="self-center"
        >
          {t("ui.load_more")}
        </Button>
      )}
      <ConfirmDialog
        open={target !== null}
        title={t("question.delete_title")}
        message={t("question.delete_confirm")}
        confirmLabel={t("ui.delete")}
        danger
        pending={remove.isPending}
        error={remove.error}
        onConfirm={() => target?.id && remove.mutate(target.id, { onSuccess: () => setTarget(null) })}
        onClose={() => setTarget(null)}
      />
    </div>
  );
}

export default function QuestionBankPage() {
  const [params, setParams] = useSearchParams();
  const { subjects, pending } = useSubjectOptions();
  const [filter, setFilter] = useState<QuestionFilter>({});
  const subjectId = params.get("subject") ?? subjects[0]?.id ?? "";

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t("nav.question_bank")}
        actions={
          subjectId ? (
            <>
              <ExportMenu subjectId={subjectId} filter={filter} />
              <ButtonLink to={`/question-bank/${subjectId}/import`} icon="upload">
                {t("question.import")}
              </ButtonLink>
              <ButtonLink to={`/question-bank/${subjectId}/new`} variant="primary" icon="plus">
                {t("question.create")}
              </ButtonLink>
            </>
          ) : undefined
        }
      />
      {pending ? (
        <Loading />
      ) : subjects.length === 0 ? (
        <EmptyState icon="layers" title={t("question.no_subjects")} />
      ) : (
        <>
          <SelectField
            label={t("question.subject")}
            value={subjectId}
            onChange={(event) => {
              setParams({ subject: event.target.value });
              setFilter({});
            }}
            wrapperClassName="max-w-md"
          >
            {subjects.map((subject) => (
              <option key={subject.id} value={subject.id}>
                {subject.name}
              </option>
            ))}
          </SelectField>
          <Filters key={subjectId} subjectId={subjectId} filter={filter} onChange={setFilter} />
          <QuestionList subjectId={subjectId} filter={filter} />
        </>
      )}
    </div>
  );
}
