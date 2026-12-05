import type { FileInfo } from "../../../shared/api/types";
import { formatBytes } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Icon, type IconName } from "../../../shared/ui/icon";
import { downloadUrl } from "../api/upload";

function iconFor(file: FileInfo): IconName {
  if (file.mime.startsWith("video/")) {
    return "video";
  }
  return "file";
}

const INLINE_TYPES = ["application/pdf", "image/"];

function opensInline(file: FileInfo): boolean {
  return INLINE_TYPES.some((type) => file.mime.startsWith(type));
}

export function FileList({ files, onRemove }: { files: FileInfo[]; onRemove?: (id: string) => void }) {
  if (files.length === 0) {
    return null;
  }
  return (
    <ul className="flex flex-col gap-2">
      {files.map((file) => (
        <li
          key={file.id}
          className="flex items-center gap-3 rounded-xl border border-line bg-white px-3 py-2"
        >
          <span className="grid size-10 shrink-0 place-items-center rounded-lg bg-brand-soft text-brand-text">
            <Icon name={iconFor(file)} />
          </span>
          <a
            href={downloadUrl(file.id, opensInline(file))}
            target="_blank"
            rel="noopener"
            className="min-w-0 flex-1 py-1"
          >
            <span className="block truncate font-semibold text-ink underline-offset-4 hover:underline">
              {file.original_name}
            </span>
            <span className="block text-sm text-muted">
              {file.extension.toUpperCase()} · {formatBytes(file.size)}
            </span>
          </a>
          {onRemove ? (
            <button
              type="button"
              onClick={() => onRemove(file.id)}
              aria-label={t("upload.remove_file", { name: file.original_name })}
              className="grid size-11 place-items-center rounded-lg text-muted hover:bg-danger-bg hover:text-danger"
            >
              <Icon name="x" />
            </button>
          ) : (
            <a
              href={downloadUrl(file.id)}
              aria-label={t("upload.download_file", { name: file.original_name })}
              className="grid size-11 place-items-center rounded-lg text-muted hover:bg-subtle"
            >
              <Icon name="download" />
            </a>
          )}
        </li>
      ))}
    </ul>
  );
}
