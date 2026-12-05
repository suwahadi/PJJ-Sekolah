import type { AttemptItem } from "../../../shared/api/types";
import { cn } from "../../../shared/lib/cn";
import { t } from "../../../shared/lib/i18n";
import { type LocalAnswer, isAnswered } from "../hooks/use-attempt-answers";

export function QuestionNav({
  items,
  answers,
  flagged,
  current,
  onGo,
  layout,
}: {
  items: AttemptItem[];
  answers: Record<string, LocalAnswer>;
  flagged: Set<string>;
  current: number;
  onGo: (index: number) => void;
  layout: "grid" | "strip";
}) {
  return (
    <ol
      aria-label={t("quiz.question_numbers")}
      className={cn(layout === "grid" ? "grid grid-cols-5 gap-2" : "flex gap-2 overflow-x-auto px-4 py-3")}
    >
      {items.map((item, index) => {
        const done = isAnswered(answers[item.id]);
        const here = index === current;
        const flag = flagged.has(item.id);
        return (
          <li key={item.id} className={layout === "strip" ? "shrink-0" : undefined}>
            <button
              type="button"
              onClick={() => onGo(index)}
              aria-current={here ? "step" : undefined}
              aria-label={t(done ? "quiz.go_answered" : "quiz.go_unanswered", { number: index + 1 })}
              className={cn(
                "relative grid size-11 place-items-center rounded-xl text-[15px] font-bold transition-colors md:size-12",
                done
                  ? "bg-brand text-brand-on"
                  : "border-[1.5px] border-line-strong bg-white text-brand-text",
                here && "ring-3 ring-accent ring-offset-1",
              )}
            >
              {index + 1}
              {flag && (
                <span
                  aria-hidden="true"
                  className="absolute -top-1 -right-1 size-3 rounded-full border-2 border-white bg-accent-strong"
                />
              )}
            </button>
          </li>
        );
      })}
    </ol>
  );
}
