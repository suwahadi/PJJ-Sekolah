import { useState } from "react";

import type { QuestionType } from "../../../shared/api/types";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { Loading } from "../../../shared/ui/feedback";
import { SelectField } from "../../../shared/ui/field";
import { type QuestionFilter, useQuestions } from "../../questionbank/api/questions";
import { QuestionSummary } from "../../questionbank/components/question-row";

export function QuestionPicker({
  subjectId,
  selected,
  onChange,
}: {
  subjectId: string;
  selected: string[];
  onChange: (ids: string[]) => void;
}) {
  const [filter, setFilter] = useState<QuestionFilter>({});
  const questions = useQuestions(subjectId, filter);
  const items = questions.data?.pages.flatMap((page) => page.data) ?? [];
  const toggle = (id: string) =>
    onChange(selected.includes(id) ? selected.filter((item) => item !== id) : [...selected, id]);
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <SelectField
          label={t("question.type")}
          value={filter.type ?? ""}
          onChange={(event) => setFilter({ ...filter, type: event.target.value as QuestionType | "" })}
          wrapperClassName="w-48"
        >
          <option value="">{t("ui.all")}</option>
          <option value="mcq">{t("quiz.type_mcq")}</option>
          <option value="essay">{t("quiz.type_essay")}</option>
        </SelectField>
        <p className="text-[15px] font-bold text-brand-text" aria-live="polite">
          {t("quiz.selected_count", { count: selected.length })}
        </p>
      </div>
      {questions.isPending ? (
        <Loading />
      ) : items.length === 0 ? (
        <p className="text-[15px] text-muted">{t("question.empty")}</p>
      ) : (
        <ul className="flex max-h-[28rem] flex-col gap-2 overflow-y-auto rounded-xl border border-line bg-subtle p-2">
          {items.map((question) =>
            question.id ? (
              <li key={question.id}>
                <label className="flex cursor-pointer items-start gap-3 rounded-lg border border-line bg-white p-3 has-[:checked]:border-brand has-[:checked]:bg-brand-soft">
                  <input
                    type="checkbox"
                    checked={selected.includes(question.id)}
                    onChange={() => question.id && toggle(question.id)}
                    className="mt-1 size-5 shrink-0 accent-[var(--brand-primary)]"
                  />
                  <QuestionSummary question={question} />
                </label>
              </li>
            ) : null,
          )}
          {questions.hasNextPage && (
            <li className="flex justify-center p-2">
              <Button
                size="sm"
                onClick={() => void questions.fetchNextPage()}
                disabled={questions.isFetchingNextPage}
              >
                {t("ui.load_more")}
              </Button>
            </li>
          )}
        </ul>
      )}
    </div>
  );
}
