import { type FormEvent, useRef, useState } from "react";
import { useParams } from "react-router";

import type { Assignment, FileInfo, Submission } from "../../../shared/api/types";
import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { formatDateTime, formatNumber } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { QueryView } from "../../../shared/ui/feedback";
import { TextAreaField } from "../../../shared/ui/field";
import { Chip, PageHeader } from "../../../shared/ui/layout";
import { Alert, Badge, Card, CardTitle } from "../../../shared/ui/surface";
import { useClassroom } from "../../classroom/api/classrooms";
import { FileList } from "../../upload/components/file-list";
import { FilePicker } from "../../upload/components/file-picker";
import { useAssignment, useSubmissionHistory, useSubmitAssignment } from "../api/assignments";
import { StudentAssignmentStatus, isPastDue } from "../components/assignment-status";
import { AssignmentTeacherView } from "../components/assignment-teacher-view";

function SubmissionCard({ submission, maxScore }: { submission: Submission; maxScore: number }) {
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

function SubmitForm({ assignment }: { assignment: Assignment }) {
  const submit = useSubmitAssignment(assignment.id);
  const key = useRef(crypto.randomUUID());
  const [text, setText] = useState("");
  const [files, setFiles] = useState<FileInfo[]>([]);
  const [done, setDone] = useState(false);
  const wantsText = assignment.submission_type !== "file";
  const wantsFile = assignment.submission_type !== "text";
  const empty =
    (assignment.submission_type === "text" && !text.trim()) ||
    (assignment.submission_type === "file" && files.length === 0) ||
    (assignment.submission_type === "both" && !text.trim() && files.length === 0);
  const closed = isPastDue(assignment) && !assignment.allow_late;

  if (closed) {
    return <Alert tone="warn">{t("assignment.closed")}</Alert>;
  }

  const send = (event: FormEvent) => {
    event.preventDefault();
    submit.mutate(
      { text: text.trim(), file_ids: files.map((file) => file.id), key: key.current },
      {
        onSuccess: () => {
          key.current = crypto.randomUUID();
          setText("");
          setFiles([]);
          setDone(true);
        },
      },
    );
  };

  return (
    <form onSubmit={send} className="flex flex-col gap-4">
      {done && <Alert tone="ok">{t("assignment.sent")}</Alert>}
      {isPastDue(assignment) && <Alert tone="warn">{t("assignment.late_warning")}</Alert>}
      {wantsText && (
        <TextAreaField
          label={t("assignment.answer_text")}
          value={text}
          onChange={(event) => {
            setText(event.target.value);
            setDone(false);
          }}
          rows={6}
          error={fieldError(submit.error, "text")}
        />
      )}
      {wantsFile && (
        <FilePicker
          purpose="submission"
          label={t("assignment.answer_files")}
          files={files}
          onChange={(next) => {
            setFiles(next);
            setDone(false);
          }}
          maxFiles={assignment.max_files}
          maxFileMb={assignment.max_file_mb}
          allowedTypes={assignment.allowed_types}
        />
      )}
      {submit.isError && <Alert tone="danger">{errorMessage(submit.error)}</Alert>}
      <Button
        type="submit"
        variant="primary"
        icon="send"
        disabled={empty || submit.isPending}
        className="w-full sm:w-auto sm:self-start"
      >
        {submit.isPending ? t("assignment.sending") : t("assignment.submit")}
      </Button>
    </form>
  );
}

function StudentSubmissions({ assignment }: { assignment: Assignment }) {
  const history = useSubmissionHistory(assignment.id);
  const versions = [...(history.data ?? [])].sort((a, b) => b.version - a.version);
  return (
    <Card className="flex flex-col gap-4 p-5 md:p-6">
      <CardTitle icon="upload" action={<StudentAssignmentStatus assignment={assignment} />}>
        {t("assignment.my_work")}
      </CardTitle>
      {versions.length > 0 && (
        <div className="flex flex-col gap-3">
          {versions.map((submission) => (
            <SubmissionCard key={submission.id} submission={submission} maxScore={assignment.max_score} />
          ))}
        </div>
      )}
      {versions.length > 0 && <p className="text-sm text-muted">{t("assignment.resubmit_hint")}</p>}
      <SubmitForm assignment={assignment} />
    </Card>
  );
}

export default function AssignmentPage() {
  const { assignmentId = "" } = useParams();
  const assignment = useAssignment(assignmentId);
  const classroom = useClassroom(assignment.data?.classroom_id ?? "");
  return (
    <QueryView query={assignment}>
      {(data) => {
        const room = classroom.data;
        return (
          <div className="flex flex-col gap-6">
            <PageHeader
              crumbs={[
                { label: t("nav.classrooms"), to: "/classrooms" },
                ...(room
                  ? [
                      {
                        label: `${room.subject_name} · ${room.class_name}`,
                        to: `/classrooms/${room.id}/assignments`,
                      },
                    ]
                  : []),
              ]}
              title={data.title}
              meta={
                <>
                  <Chip icon="clock">{t("assignment.due", { date: formatDateTime(data.due_at) })}</Chip>
                  <Chip icon="award">{t("assignment.max_score", { score: data.max_score })}</Chip>
                  {data.allow_late && <Chip icon="info">{t("assignment.allow_late")}</Chip>}
                </>
              }
            />
            <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
              <div className="flex flex-col gap-6">
                <Card className="flex flex-col gap-4 p-5 md:p-6">
                  <CardTitle icon="info">{t("assignment.instructions")}</CardTitle>
                  <p className="text-[16px] leading-relaxed whitespace-pre-line">
                    {data.instructions || t("assignment.no_instructions")}
                  </p>
                  {data.attachments && <FileList files={data.attachments} />}
                </Card>
              </div>
              {room?.can_manage ? (
                <AssignmentTeacherView assignment={data} />
              ) : (
                <StudentSubmissions assignment={data} />
              )}
            </div>
          </div>
        );
      }}
    </QueryView>
  );
}
