import { useState } from "react";
import { useNavigate, useParams } from "react-router";

import type { Assignment, FileInfo } from "../../../shared/api/types";
import { fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { QueryView } from "../../../shared/ui/feedback";
import { CheckboxField, SelectField, TextAreaField, TextField } from "../../../shared/ui/field";
import { DateTimeField, FormCard, FormSection, numberOrUndefined, splitList } from "../../../shared/ui/form";
import { PageHeader } from "../../../shared/ui/layout";
import { type PublishStatus, PublishFields } from "../../../shared/ui/publish-fields";
import { useClassroom } from "../../classroom/api/classrooms";
import { FilePicker } from "../../upload/components/file-picker";
import { useAssignment, useSaveAssignment } from "../api/assignments";

type SubmissionType = Assignment["submission_type"];

function AssignmentForm({ classroomId, assignment }: { classroomId: string; assignment?: Assignment }) {
  const navigate = useNavigate();
  const classroom = useClassroom(classroomId);
  const save = useSaveAssignment(classroomId, assignment?.id);
  const [title, setTitle] = useState(assignment?.title ?? "");
  const [instructions, setInstructions] = useState(assignment?.instructions ?? "");
  const [dueAt, setDueAt] = useState(assignment?.due_at ?? "");
  const [maxScore, setMaxScore] = useState(assignment ? String(assignment.max_score) : "");
  const [type, setType] = useState<SubmissionType>(assignment?.submission_type ?? "both");
  const [allowedTypes, setAllowedTypes] = useState(assignment?.allowed_types.join(", ") ?? "");
  const [maxFileMb, setMaxFileMb] = useState(assignment ? String(assignment.max_file_mb) : "");
  const [maxFiles, setMaxFiles] = useState(assignment ? String(assignment.max_files) : "");
  const [allowLate, setAllowLate] = useState(assignment?.allow_late ?? false);
  const [files, setFiles] = useState<FileInfo[]>(assignment?.attachments ?? []);
  const [status, setStatus] = useState<PublishStatus>(assignment?.status ?? "draft");
  const [publishAt, setPublishAt] = useState(assignment?.publish_at ?? "");
  const error = save.error;
  const back = assignment ? `/assignments/${assignment.id}` : `/classrooms/${classroomId}/assignments`;

  const submit = () => {
    const types = splitList(allowedTypes).map((ext) => ext.replace(/^\./, "").toLowerCase());
    const fileMb = numberOrUndefined(maxFileMb);
    const fileCount = numberOrUndefined(maxFiles);
    save.mutate(
      {
        title: title.trim(),
        due_at: dueAt,
        max_score: numberOrUndefined(maxScore) ?? 0,
        submission_type: type,
        status,
        allow_late: allowLate,
        ...(instructions.trim() ? { instructions: instructions.trim() } : {}),
        ...(type !== "text" && types.length > 0 ? { allowed_types: types } : {}),
        ...(type !== "text" && fileMb !== undefined ? { max_file_mb: fileMb } : {}),
        ...(type !== "text" && fileCount !== undefined ? { max_files: fileCount } : {}),
        ...(status === "published" && publishAt ? { publish_at: publishAt } : {}),
        attachment_ids: files.map((file) => file.id),
      },
      { onSuccess: (saved) => void navigate(`/assignments/${saved.id}`) },
    );
  };

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
      <PageHeader
        crumbs={[
          { label: t("nav.classrooms"), to: "/classrooms" },
          ...(classroom.data
            ? [
                {
                  label: `${classroom.data.subject_name} · ${classroom.data.class_name}`,
                  to: `/classrooms/${classroomId}/assignments`,
                },
              ]
            : []),
        ]}
        title={assignment ? t("assignment.edit_title") : t("assignment.create_title")}
      />
      <FormCard
        onSubmit={submit}
        error={error}
        pending={save.isPending}
        submitLabel={t("ui.save")}
        onCancel={() => void navigate(back)}
      >
        <FormSection title={t("assignment.section_task")}>
          <TextField
            label={t("assignment.title_label")}
            value={title}
            onChange={(event) => setTitle(event.target.value)}
            required
            error={fieldError(error, "title")}
          />
          <TextAreaField
            label={t("assignment.instructions")}
            value={instructions}
            onChange={(event) => setInstructions(event.target.value)}
            rows={6}
            error={fieldError(error, "instructions")}
          />
          <FilePicker
            purpose="assignment"
            label={t("meeting.attachments")}
            files={files}
            onChange={setFiles}
          />
        </FormSection>
        <FormSection title={t("assignment.section_rules")}>
          <div className="grid gap-4 sm:grid-cols-2">
            <DateTimeField
              label={t("assignment.due_label")}
              value={dueAt}
              onChange={setDueAt}
              required
              error={fieldError(error, "due_at")}
            />
            <TextField
              label={t("assignment.max_score_label")}
              inputMode="numeric"
              value={maxScore}
              onChange={(event) => setMaxScore(event.target.value)}
              required
              error={fieldError(error, "max_score")}
            />
          </div>
          <CheckboxField
            label={t("assignment.allow_late_label")}
            checked={allowLate}
            onChange={(event) => setAllowLate(event.target.checked)}
          />
        </FormSection>
        <FormSection title={t("assignment.section_submission")}>
          <div className="grid gap-4 sm:grid-cols-2">
            <SelectField
              label={t("assignment.type_label")}
              value={type}
              onChange={(event) => setType(event.target.value as SubmissionType)}
              error={fieldError(error, "submission_type")}
            >
              <option value="both">{t("assignment.type_both")}</option>
              <option value="text">{t("assignment.type_text")}</option>
              <option value="file">{t("assignment.type_file")}</option>
            </SelectField>
            {type !== "text" && (
              <>
                <TextField
                  label={t("assignment.allowed_types_label")}
                  value={allowedTypes}
                  onChange={(event) => setAllowedTypes(event.target.value)}
                  hint={t("assignment.allowed_types_hint")}
                  error={fieldError(error, "allowed_types")}
                />
                <TextField
                  label={t("assignment.max_file_mb_label")}
                  inputMode="numeric"
                  value={maxFileMb}
                  onChange={(event) => setMaxFileMb(event.target.value)}
                  hint={t("assignment.default_hint")}
                  error={fieldError(error, "max_file_mb")}
                />
                <TextField
                  label={t("assignment.max_files_label")}
                  inputMode="numeric"
                  value={maxFiles}
                  onChange={(event) => setMaxFiles(event.target.value)}
                  hint={t("assignment.default_hint")}
                  error={fieldError(error, "max_files")}
                />
              </>
            )}
          </div>
        </FormSection>
        <PublishFields
          status={status}
          publishAt={publishAt}
          onStatus={setStatus}
          onPublishAt={setPublishAt}
          error={error}
        />
      </FormCard>
    </div>
  );
}

export default function AssignmentFormPage() {
  const { classroomId = "", assignmentId = "" } = useParams();
  const assignment = useAssignment(assignmentId);
  if (!assignmentId) {
    return <AssignmentForm classroomId={classroomId} />;
  }
  return (
    <QueryView query={assignment}>
      {(data) => <AssignmentForm classroomId={data.classroom_id} assignment={data} />}
    </QueryView>
  );
}
