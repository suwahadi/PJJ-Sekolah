import type { Question } from "../../../shared/api/types";
import { t } from "../../../shared/lib/i18n";
import { Badge } from "../../../shared/ui/surface";
import { difficultyLabel, difficultyTone, typeLabel } from "./labels";

export function QuestionSummary({ question }: { question: Question }) {
  return (
    <div className="flex min-w-0 flex-1 flex-col gap-2">
      <p className="line-clamp-3 text-[15px] leading-relaxed whitespace-pre-line">{question.body}</p>
      <div className="flex flex-wrap items-center gap-1.5">
        <Badge tone="brand">{t(typeLabel[question.type])}</Badge>
        <Badge tone={difficultyTone[question.difficulty]}>{t(difficultyLabel[question.difficulty])}</Badge>
        <Badge tone="neutral">{t("question.weight_value", { weight: question.weight })}</Badge>
        {question.tags.map((tag) => (
          <span
            key={tag}
            className="rounded-full border border-line px-2.5 py-0.5 text-[13px] font-semibold text-soft"
          >
            #{tag}
          </span>
        ))}
      </div>
    </div>
  );
}
