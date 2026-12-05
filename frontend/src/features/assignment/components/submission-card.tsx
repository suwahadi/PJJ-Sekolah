import type { Submission } from "../../../shared/api/types";
import { formatDateTime, formatNumber } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Badge } from "../../../shared/ui/surface";
import { FileList } from "../../upload/components/file-list";

export function SubmissionCard({ submission, maxScore }: { submission: Submission; maxScore: number }) {
  return (
    <div className="flex flex-col gap-3 rounded-xl border border-line bg-white p-4">
      <div className="flex flex-wrap items-center gap-2">
        <span className="font-bold">{t("assignment.version", { version: submission.version })}</span>
        <span className="text-sm text-muted">{formatDateTime(submission.submitted_at)}</span>
        {submission.is_late && <Badge tone="warn">{t("assignment.late")}</Badge>}
        {submission.is_current && <Badge tone="brand">{t("assignment.current_version")}</Badge>}
      </div>
      {submission.text && (
        <p className="text-[15px] leading-relaxed whitespace-pre-line">{submission.text}</p>
      )}
      {submission.files && <FileList files={submission.files} />}
      {submission.score !== null && (
        <div className="rounded-xl bg-ok-bg px-4 py-3 text-ok">
          <p className="text-lg font-extrabold">
            {t("assignment.score_of", { score: formatNumber(submission.score, 1), max: maxScore })}
          </p>
          {submission.feedback && (
            <p className="mt-1 text-[15px] whitespace-pre-line text-ink">{submission.feedback}</p>
          )}
        </div>
      )}
    </div>
  );
}
