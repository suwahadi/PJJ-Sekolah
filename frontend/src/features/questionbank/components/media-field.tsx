import { useId, useRef } from "react";

import { errorMessage } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { Alert } from "../../../shared/ui/surface";
import { QuestionMedia } from "../../quiz/components/question-view";
import { useUpload } from "../../upload/api/upload";

export function MediaField({
  label,
  value,
  onChange,
}: {
  label: string;
  value: string | null;
  onChange: (fileId: string | null) => void;
}) {
  const upload = useUpload("question");
  const input = useRef<HTMLInputElement>(null);
  const id = useId();
  return (
    <div className="flex flex-col gap-2">
      <span id={id} className="text-[15px] font-semibold text-soft">
        {label}
      </span>
      {value && <QuestionMedia fileId={value} alt={label} />}
      <div className="flex flex-wrap gap-2">
        <input
          ref={input}
          type="file"
          accept="image/*"
          className="sr-only"
          aria-labelledby={id}
          onChange={(event) => {
            const file = event.target.files?.[0];
            event.target.value = "";
            if (file) {
              upload.mutate(file, { onSuccess: (info) => onChange(info.id) });
            }
          }}
        />
        <Button size="sm" icon="upload" onClick={() => input.current?.click()} disabled={upload.isPending}>
          {upload.isPending
            ? t("upload.uploading")
            : value
              ? t("question.media_replace")
              : t("question.media_add")}
        </Button>
        {value && (
          <Button size="sm" variant="ghost" icon="x" onClick={() => onChange(null)}>
            {t("question.media_remove")}
          </Button>
        )}
      </div>
      {upload.isError && <Alert tone="danger">{errorMessage(upload.error)}</Alert>}
    </div>
  );
}
