import { fieldError } from "../lib/errors";
import { t } from "../lib/i18n";
import { DateTimeField, FormSection } from "./form";

export type PublishStatus = "draft" | "published";

export function PublishFields({
  status,
  publishAt,
  onStatus,
  onPublishAt,
  error,
}: {
  status: PublishStatus;
  publishAt: string;
  onStatus: (value: PublishStatus) => void;
  onPublishAt: (value: string) => void;
  error: unknown;
}) {
  const options: { value: PublishStatus; label: string; hint: string }[] = [
    { value: "draft", label: t("publish.draft"), hint: t("publish.draft_hint") },
    { value: "published", label: t("publish.publish"), hint: t("publish.publish_hint") },
  ];
  return (
    <FormSection title={t("publish.section")}>
      <div role="radiogroup" aria-label={t("publish.section")} className="grid gap-3 sm:grid-cols-2">
        {options.map((option) => (
          <label
            key={option.value}
            className="flex min-h-14 cursor-pointer items-start gap-3 rounded-xl border border-line bg-white p-4 has-[:checked]:border-brand has-[:checked]:bg-brand-soft"
          >
            <input
              type="radio"
              name="publish-status"
              value={option.value}
              checked={status === option.value}
              onChange={() => onStatus(option.value)}
              className="mt-1 size-5 accent-[var(--brand-primary)]"
            />
            <span className="flex flex-col">
              <span className="font-bold">{option.label}</span>
              <span className="text-sm text-muted">{option.hint}</span>
            </span>
          </label>
        ))}
      </div>
      {status === "published" && (
        <DateTimeField
          label={t("publish.publish_at")}
          hint={t("publish.publish_at_hint")}
          value={publishAt}
          onChange={onPublishAt}
          error={fieldError(error, "publish_at")}
        />
      )}
    </FormSection>
  );
}
