import { useState } from "react";
import { useNavigate } from "react-router";

import type { Assignment, SubmissionRosterEntry } from "../../../shared/api/types";
import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { formatDateTime, formatNumber } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button, ButtonLink } from "../../../shared/ui/button";
import { Loading, QueryView } from "../../../shared/ui/feedback";
import { TextAreaField, TextField } from "../../../shared/ui/field";
import { numberOrUndefined } from "../../../shared/ui/form";
import { ConfirmDialog, Dialog } from "../../../shared/ui/layout";
import { PublishBadge } from "../../../shared/ui/publish-badge";
import { Alert, Badge, Card, CardTitle, Stat } from "../../../shared/ui/surface";
import {
  useDeleteAssignment,
  useDuplicates,
  useGradeSubmission,
  useSubmissionHistory,
  useSubmissionRoster,
} from "../api/assignments";
import { SubmissionCard } from "./submission-card";

function GradeDialog({
  assignment,
  entry,
  roster,
  onSelect,
  onClose,
}: {
  assignment: Assignment;
  entry: SubmissionRosterEntry;
  roster: SubmissionRosterEntry[];
  onSelect: (entry: SubmissionRosterEntry | null) => void;
  onClose: () => void;
}) {
  const submission = entry.submission;
  const history = useSubmissionHistory(assignment.id, entry.student_id, Boolean(submission));
  const grade = useGradeSubmission(assignment.id);
  const [score, setScore] = useState(
    submission?.score !== null && submission?.score !== undefined ? String(submission.score) : "",
  );
  const [feedback, setFeedback] = useState(submission?.feedback ?? "");
  const older = (history.data ?? []).filter((item) => !item.is_current).sort((a, b) => b.version - a.version);

  const save = (next: boolean) => {
    if (!submission) {
      return;
    }
    grade.mutate(
      {
        submissionId: submission.id,
        score: numberOrUndefined(score) ?? Number.NaN,
        feedback: feedback.trim(),
      },
      {
        onSuccess: (result) => {
          if (!next) {
            onClose();
            return;
          }
          const following = roster.find((item) => item.submission?.id === result.next_submission_id);
          onSelect(following ?? null);
        },
      },
    );
  };

  return (
    <Dialog
      open
      title={entry.student_name}
      onClose={onClose}
      footer={
        submission ? (
          <>
            <Button onClick={() => save(false)} disabled={grade.isPending}>
              {t("ui.save")}
            </Button>
            <Button variant="primary" icon="right" onClick={() => save(true)} disabled={grade.isPending}>
              {t("assignment.save_next")}
            </Button>
          </>
        ) : undefined
      }
    >
      {submission ? (
        <div className="flex flex-col gap-4">
          <SubmissionCard submission={submission} maxScore={assignment.max_score} />
          <TextField
            label={t("assignment.score_label", { max: assignment.max_score })}
            inputMode="decimal"
            value={score}
            onChange={(event) => setScore(event.target.value)}
            error={fieldError(grade.error, "score")}
          />
          <TextAreaField
            label={t("assignment.feedback_label")}
            value={feedback}
            onChange={(event) => setFeedback(event.target.value)}
            rows={3}
            error={fieldError(grade.error, "feedback")}
          />
          {grade.isError && !fieldError(grade.error, "score") && (
            <Alert tone="danger">{errorMessage(grade.error)}</Alert>
          )}
          {history.isPending ? (
            <Loading />
          ) : (
            older.length > 0 && (
              <details className="rounded-xl border border-line bg-subtle p-3">
                <summary className="cursor-pointer font-semibold">
                  {t("assignment.older_versions", { count: older.length })}
                </summary>
                <div className="mt-3 flex flex-col gap-3">
                  {older.map((item) => (
                    <SubmissionCard key={item.id} submission={item} maxScore={assignment.max_score} />
                  ))}
                </div>
              </details>
            )
          )}
        </div>
      ) : (
        <p className="text-[15px] text-muted">{t("assignment.not_submitted")}</p>
      )}
    </Dialog>
  );
}

function rosterStatus(entry: SubmissionRosterEntry) {
  const submission = entry.submission;
  if (!submission) {
    return <Badge tone="neutral">{t("assignment.not_submitted")}</Badge>;
  }
  if (submission.score !== null) {
    return <Badge tone="ok">{formatNumber(submission.score, 1)}</Badge>;
  }
  return <Badge tone={submission.is_late ? "warn" : "info"}>{t("assignment.needs_grading")}</Badge>;
}

function Duplicates({ assignmentId, roster }: { assignmentId: string; roster: SubmissionRosterEntry[] }) {
  const duplicates = useDuplicates(assignmentId);
  const groups = duplicates.data ?? [];
  if (groups.length === 0) {
    return null;
  }
  const name = (studentId: string) =>
    roster.find((entry) => entry.student_id === studentId)?.student_name ?? "";
  return (
    <Alert tone="warn">
      <p className="font-bold">{t("assignment.duplicates_title")}</p>
      <ul className="mt-1 list-disc pl-5">
        {groups.map((group) => (
          <li key={group.sha256}>
            {group.entries[0]?.file_name}: {group.entries.map((item) => name(item.student_id)).join(", ")}
          </li>
        ))}
      </ul>
    </Alert>
  );
}

export function AssignmentTeacherView({ assignment }: { assignment: Assignment }) {
  const navigate = useNavigate();
  const roster = useSubmissionRoster(assignment.id);
  const remove = useDeleteAssignment(assignment.classroom_id);
  const [active, setActive] = useState<SubmissionRosterEntry | null>(null);
  const [confirming, setConfirming] = useState(false);

  return (
    <div className="flex flex-col gap-6">
      <Card className="flex flex-col gap-3 p-5">
        <div className="flex items-center justify-between gap-3">
          <PublishBadge state={assignment.state} publishAt={assignment.publish_at} />
        </div>
        <div className="grid grid-cols-2 gap-2.5">
          <ButtonLink to={`/assignments/${assignment.id}/edit`} icon="edit">
            {t("ui.edit")}
          </ButtonLink>
          <Button variant="danger" icon="trash" onClick={() => setConfirming(true)}>
            {t("ui.delete")}
          </Button>
        </div>
        {remove.isError && <Alert tone="danger">{errorMessage(remove.error)}</Alert>}
      </Card>
      <QueryView query={roster}>
        {(entries) => {
          const submitted = entries.filter((entry) => entry.submission);
          const graded = submitted.filter((entry) => entry.submission?.score !== null);
          return (
            <>
              <div className="grid grid-cols-3 gap-2 sm:gap-3">
                <Stat
                  label={t("assignment.stat_submitted")}
                  value={`${submitted.length}/${entries.length}`}
                />
                <Stat label={t("assignment.stat_graded")} value={graded.length} />
                <Stat label={t("assignment.stat_waiting")} value={submitted.length - graded.length} />
              </div>
              <Duplicates assignmentId={assignment.id} roster={entries} />
              <Card className="flex flex-col gap-2 p-5">
                <CardTitle icon="users">{t("assignment.roster_title")}</CardTitle>
                <ul className="flex flex-col divide-y divide-line">
                  {entries.map((entry) => (
                    <li key={entry.student_id}>
                      <button
                        type="button"
                        onClick={() => setActive(entry)}
                        className="flex min-h-14 w-full items-center gap-3 py-2 text-left hover:bg-subtle"
                      >
                        <span className="min-w-0 flex-1">
                          <span className="block font-semibold">{entry.student_name}</span>
                          {entry.submission && (
                            <span className="block text-sm text-muted">
                              {formatDateTime(entry.submission.submitted_at)}
                              {entry.submission.is_late ? ` · ${t("assignment.late")}` : ""}
                            </span>
                          )}
                        </span>
                        {rosterStatus(entry)}
                      </button>
                    </li>
                  ))}
                </ul>
              </Card>
              {active && (
                <GradeDialog
                  key={active.student_id}
                  assignment={assignment}
                  entry={active}
                  roster={entries}
                  onSelect={setActive}
                  onClose={() => setActive(null)}
                />
              )}
            </>
          );
        }}
      </QueryView>
      <ConfirmDialog
        open={confirming}
        title={t("assignment.delete_title")}
        message={t("assignment.delete_confirm")}
        confirmLabel={t("ui.delete")}
        danger
        pending={remove.isPending}
        onConfirm={() =>
          remove.mutate(assignment.id, {
            onSuccess: () =>
              void navigate(`/classrooms/${assignment.classroom_id}/assignments`, { replace: true }),
          })
        }
        onClose={() => setConfirming(false)}
      />
    </div>
  );
}
