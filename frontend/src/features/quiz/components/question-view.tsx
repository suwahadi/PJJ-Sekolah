import type { AttemptItem } from "../../../shared/api/types";
import { cn } from "../../../shared/lib/cn";
import { t } from "../../../shared/lib/i18n";
import { downloadUrl } from "../../upload/api/upload";
import type { LocalAnswer } from "../hooks/use-attempt-answers";

const OPTION_KEYS = ["A", "B", "C", "D", "E", "F", "G", "H"];

export function optionKey(index: number): string {
  return OPTION_KEYS[index] ?? String(index + 1);
}

export function QuestionMedia({ fileId, alt }: { fileId: string | null; alt: string }) {
  if (!fileId) {
    return null;
  }
  return (
    <img
      src={downloadUrl(fileId, true)}
      alt={alt}
      loading="lazy"
      className="max-h-80 w-auto max-w-full rounded-xl border border-line bg-white object-contain"
    />
  );
}

export function QuestionView({
  item,
  answer,
  disabled,
  onChoose,
  onEssay,
}: {
  item: AttemptItem;
  answer: LocalAnswer | undefined;
  disabled: boolean;
  onChoose: (optionId: string) => void;
  onEssay: (text: string) => void;
}) {
  const headingId = `question-${item.id}`;
  return (
    <div className="flex flex-col gap-5">
      <h2
        id={headingId}
        className="text-[19px] leading-relaxed font-semibold whitespace-pre-line text-ink md:text-[21px]"
      >
        {item.body}
      </h2>
      <QuestionMedia fileId={item.media_file_id} alt={t("quiz.question_image")} />
      {item.type === "mcq" ? (
        <div role="radiogroup" aria-labelledby={headingId} className="flex flex-col gap-3">
          {item.options.map((option, index) => {
            const checked = answer?.optionId === option.id;
            return (
              <button
                key={option.id}
                type="button"
                role="radio"
                aria-checked={checked}
                disabled={disabled}
                onClick={() => onChoose(option.id)}
                className={cn(
                  "flex min-h-15 w-full items-center gap-4 rounded-2xl border px-4 py-3 text-left text-[17px] transition-colors",
                  checked
                    ? "border-2 border-brand bg-accent-soft"
                    : "border-line-strong bg-white hover:border-brand",
                  disabled && "cursor-not-allowed opacity-70",
                )}
              >
                <span
                  className={cn(
                    "grid size-10 shrink-0 place-items-center rounded-xl text-base font-extrabold",
                    checked ? "bg-brand text-brand-on" : "bg-neutral-bg text-brand-text",
                  )}
                >
                  {optionKey(index)}
                </span>
                <span className="min-w-0 flex-1">
                  <span className="whitespace-pre-line">{option.body}</span>
                  {option.media_file_id && (
                    <span className="mt-2 block">
                      <QuestionMedia
                        fileId={option.media_file_id}
                        alt={t("quiz.option_image", { key: optionKey(index) })}
                      />
                    </span>
                  )}
                </span>
              </button>
            );
          })}
        </div>
      ) : (
        <div className="flex flex-col gap-2">
          <label htmlFor={`essay-${item.id}`} className="text-[15px] font-semibold text-soft">
            {t("quiz.essay_label")}
          </label>
          <textarea
            id={`essay-${item.id}`}
            value={answer?.essayText ?? ""}
            onChange={(event) => onEssay(event.target.value)}
            disabled={disabled}
            rows={8}
            className="w-full rounded-xl border border-line-strong bg-white px-4 py-3 text-[17px] leading-relaxed focus:border-brand focus:outline-none"
          />
        </div>
      )}
    </div>
  );
}
