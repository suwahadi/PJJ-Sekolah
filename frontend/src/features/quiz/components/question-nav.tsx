import { useEffect, useRef } from "react";

import type { AttemptItem } from "../../../shared/api/types";
import { cn } from "../../../shared/lib/cn";
import { t } from "../../../shared/lib/i18n";
import { Icon } from "../../../shared/ui/icon";
import { type LocalAnswer, isAnswered } from "../hooks/use-attempt-answers";

export function QuestionNav({
  items,
  answers,
  flagged,
  current,
  onGo,
  layout,
  onSubmit,
}: {
  items: AttemptItem[];
  answers: Record<string, LocalAnswer>;
  flagged: Set<string>;
  current: number;
  onGo: (index: number) => void;
  layout: "grid" | "strip";
  onSubmit?: () => void;
}) {
  const currentRef = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (layout === "strip") {
      currentRef.current?.scrollIntoView?.({ inline: "center", block: "nearest" });
    }
  }, [current, layout]);
  return (
    <ol
      aria-label={t("quiz.question_numbers")}
      className={cn(layout === "grid" ? "grid grid-cols-5 gap-2" : "flex gap-2 overflow-x-auto px-4 py-3")}
    >
      {items.map((item, index) => {
        const done = isAnswered(answers[item.id]);
        const here = index === current;
        const flag = flagged.has(item.id);
        const label = t(done ? "quiz.go_answered" : "quiz.go_unanswered", { number: index + 1 });
        return (
          <li key={item.id} className={layout === "strip" ? "shrink-0" : undefined}>
            <button
              ref={here ? currentRef : undefined}
              type="button"
              onClick={() => onGo(index)}
              aria-current={here ? "step" : undefined}
              aria-label={flag ? `${label}, ${t("quiz.flagged")}` : label}
              className={cn(
                "relative grid size-11 place-items-center rounded-xl text-base font-bold transition-colors md:size-12",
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
      {layout === "strip" && onSubmit && (
        <li className="shrink-0">
          <button
            type="button"
            onClick={onSubmit}
            className="flex h-11 items-center gap-1.5 rounded-xl bg-accent px-3 font-bold text-[#12403c]"
          >
            <Icon name="check" className="size-4" />
            {t("quiz.submit")}
          </button>
        </li>
      )}
    </ol>
  );
}
