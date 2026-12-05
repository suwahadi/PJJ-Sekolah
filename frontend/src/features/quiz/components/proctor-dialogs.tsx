import { useState } from "react";

import type { Attempt } from "../../../shared/api/types";
import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { formatTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { QueryView } from "../../../shared/ui/feedback";
import { TextAreaField, TextField } from "../../../shared/ui/field";
import { numberOrUndefined } from "../../../shared/ui/form";
import { Dialog } from "../../../shared/ui/layout";
import { Alert, Badge } from "../../../shared/ui/surface";
import { type ProctorAction, useAttemptTimeline, useProctor } from "../api/quizzes";
import { timelineLabel } from "./timeline-labels";

const actionTitle: Record<ProctorAction, "quiz.unlock" | "quiz.extend" | "quiz.reset"> = {
  unlock: "quiz.unlock",
  extend: "quiz.extend",
  reset: "quiz.reset",
};

const actionHint: Record<ProctorAction, "quiz.unlock_hint" | "quiz.extend_hint" | "quiz.reset_hint"> = {
  unlock: "quiz.unlock_hint",
  extend: "quiz.extend_hint",
  reset: "quiz.reset_hint",
};

export function ProctorDialog({
  quizId,
  attempt,
  action,
  onClose,
}: {
  quizId: string;
  attempt: Attempt;
  action: ProctorAction;
  onClose: () => void;
}) {
  const proctor = useProctor(quizId);
  const [reason, setReason] = useState("");
  const [minutes, setMinutes] = useState("");
  const wantsMinutes = action !== "reset";
  const submit = () => {
    const extra = numberOrUndefined(minutes);
    proctor.mutate(
      {
        attemptId: attempt.id,
        action,
        body: { reason: reason.trim(), ...(wantsMinutes && extra !== undefined ? { minutes: extra } : {}) },
      },
      { onSuccess: onClose },
    );
  };
  return (
    <Dialog
      open
      title={`${t(actionTitle[action])} · ${attempt.student_name ?? ""}`}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t("ui.cancel")}</Button>
          <Button
            variant={action === "reset" ? "danger" : "primary"}
            onClick={submit}
            disabled={proctor.isPending}
          >
            {t(actionTitle[action])}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <p className="text-[15px] text-muted">{t(actionHint[action])}</p>
        <TextAreaField
          label={t("quiz.reason_label")}
          value={reason}
          onChange={(event) => setReason(event.target.value)}
          rows={2}
          required
          error={fieldError(proctor.error, "reason")}
        />
        {wantsMinutes && (
          <TextField
            label={t("quiz.extra_minutes")}
            inputMode="numeric"
            value={minutes}
            onChange={(event) => setMinutes(event.target.value)}
            error={fieldError(proctor.error, "minutes")}
          />
        )}
        {proctor.isError && !fieldError(proctor.error, "reason") && (
          <Alert tone="danger">{errorMessage(proctor.error)}</Alert>
        )}
      </div>
    </Dialog>
  );
}

export function TimelineDialog({ attempt, onClose }: { attempt: Attempt; onClose: () => void }) {
  const timeline = useAttemptTimeline(attempt.id);
  return (
    <Dialog open title={`${t("quiz.timeline")} · ${attempt.student_name ?? ""}`} onClose={onClose}>
      <QueryView query={timeline}>
        {(data) => (
          <ol className="flex flex-col gap-2">
            {data.entries.map((entry, index) => (
              <li
                key={`${entry.at}-${index}`}
                className="flex flex-wrap items-center gap-2 border-b border-line py-2 last:border-b-0"
              >
                <span className="w-16 text-sm font-semibold tabular-nums text-muted">
                  {formatTime(entry.at)}
                </span>
                <span className="flex-1 text-[15px]">{t(timelineLabel(entry.type))}</span>
                {entry.counted && <Badge tone="danger">{t("quiz.violation")}</Badge>}
              </li>
            ))}
          </ol>
        )}
      </QueryView>
    </Dialog>
  );
}
