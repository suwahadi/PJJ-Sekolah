import { type ChangeEvent, useId, useRef, useState } from "react";

import type { FileInfo } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Icon } from "../../../shared/ui/icon";
import { Alert } from "../../../shared/ui/surface";
import { type UploadPurpose, uploadFile } from "../api/upload";
import { FileList } from "./file-list";

const BYTES_PER_MB = 1024 * 1024;

export function FilePicker({
  purpose,
  files,
  onChange,
  maxFiles,
  maxFileMb,
  allowedTypes,
  label,
}: {
  purpose: UploadPurpose;
  files: FileInfo[];
  onChange: (files: FileInfo[]) => void;
  maxFiles?: number;
  maxFileMb?: number;
  allowedTypes?: string[];
  label: string;
}) {
  const inputId = useId();
  const input = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(0);
  const [error, setError] = useState<string | null>(null);
  const remaining = maxFiles ? maxFiles - files.length : Infinity;
  const accept =
    allowedTypes && allowedTypes.length > 0 ? allowedTypes.map((ext) => `.${ext}`).join(",") : undefined;

  const pick = async (event: ChangeEvent<HTMLInputElement>) => {
    const chosen = Array.from(event.target.files ?? []).slice(0, Math.max(0, remaining));
    event.target.value = "";
    setError(null);
    const tooBig = maxFileMb ? chosen.find((file) => file.size > maxFileMb * BYTES_PER_MB) : undefined;
    if (tooBig && maxFileMb) {
      setError(t("upload.too_big", { name: tooBig.name, size: maxFileMb }));
      return;
    }
    let next = files;
    for (const file of chosen) {
      setBusy((count) => count + 1);
      try {
        const uploaded = await uploadFile(file, purpose);
        next = [...next, uploaded];
        onChange(next);
      } catch (cause) {
        setError(`${file.name}: ${errorMessage(cause)}`);
      } finally {
        setBusy((count) => count - 1);
      }
    }
  };

  const hints = [
    allowedTypes && allowedTypes.length > 0 ? allowedTypes.map((ext) => ext.toUpperCase()).join(", ") : null,
    maxFileMb ? t("upload.max_size", { size: maxFileMb }) : null,
    maxFiles ? t("upload.max_files", { count: maxFiles }) : null,
  ].filter(Boolean);

  return (
    <div className="flex flex-col gap-3">
      <span className="text-[15px] font-semibold text-soft">{label}</span>
      <FileList files={files} onRemove={(id) => onChange(files.filter((file) => file.id !== id))} />
      {remaining > 0 && (
        <label
          htmlFor={inputId}
          className="flex min-h-24 cursor-pointer flex-col items-center justify-center gap-1.5 rounded-xl border-2 border-dashed border-line-strong bg-subtle px-4 py-4 text-center hover:border-brand"
        >
          <Icon name="upload" className="size-6 text-brand-text" />
          <span className="font-bold text-brand-text">
            {busy > 0 ? t("upload.uploading") : t("upload.choose")}
          </span>
          {hints.length > 0 && <span className="text-sm text-muted">{hints.join(" · ")}</span>}
          <input
            ref={input}
            id={inputId}
            type="file"
            className="sr-only"
            multiple={remaining > 1}
            {...(accept ? { accept } : {})}
            onChange={(event) => void pick(event)}
            disabled={busy > 0}
          />
        </label>
      )}
      {error && <Alert tone="danger">{error}</Alert>}
    </div>
  );
}
