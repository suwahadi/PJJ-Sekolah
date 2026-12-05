import { useState } from "react";

import type { Weights } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { TextField } from "../../../shared/ui/field";
import { numberOrUndefined } from "../../../shared/ui/form";
import { Dialog } from "../../../shared/ui/layout";
import { Alert } from "../../../shared/ui/surface";
import { useSaveWeights } from "../api/grades";

const FULL = 100;

export function WeightsDialog({
  classroomId,
  weights,
  onClose,
}: {
  classroomId: string;
  weights: Weights;
  onClose: () => void;
}) {
  const save = useSaveWeights(classroomId);
  const [draft, setDraft] = useState({
    assignment: String(weights.assignment),
    quiz: String(weights.quiz),
    attendance: String(weights.attendance),
  });
  const parsed: Weights = {
    assignment: numberOrUndefined(draft.assignment) ?? 0,
    quiz: numberOrUndefined(draft.quiz) ?? 0,
    attendance: numberOrUndefined(draft.attendance) ?? 0,
  };
  const total = parsed.assignment + parsed.quiz + parsed.attendance;
  return (
    <Dialog
      open
      title={t("grade.weights_title")}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t("ui.cancel")}</Button>
          <Button
            variant="primary"
            onClick={() => save.mutate(parsed, { onSuccess: onClose })}
            disabled={save.isPending || total !== FULL}
          >
            {t("ui.save")}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <p className="text-[15px] text-muted">{t("grade.weights_hint")}</p>
        <div className="grid grid-cols-3 gap-3">
          <TextField
            label={t("grade.assignments")}
            inputMode="numeric"
            value={draft.assignment}
            onChange={(event) => setDraft({ ...draft, assignment: event.target.value })}
          />
          <TextField
            label={t("grade.quizzes")}
            inputMode="numeric"
            value={draft.quiz}
            onChange={(event) => setDraft({ ...draft, quiz: event.target.value })}
          />
          <TextField
            label={t("grade.attendance")}
            inputMode="numeric"
            value={draft.attendance}
            onChange={(event) => setDraft({ ...draft, attendance: event.target.value })}
          />
        </div>
        <p className={total === FULL ? "font-bold text-ok" : "font-bold text-danger"} aria-live="polite">
          {t("grade.weights_total", { total })}
        </p>
        {save.isError && <Alert tone="danger">{errorMessage(save.error)}</Alert>}
      </div>
    </Dialog>
  );
}
