import { useState } from "react";

import type { TeachingAssignment } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button, IconButton } from "../../../shared/ui/button";
import { EmptyState, Loading, QueryView } from "../../../shared/ui/feedback";
import { SelectField } from "../../../shared/ui/field";
import { ConfirmDialog, Dialog, PageHeader } from "../../../shared/ui/layout";
import { Alert, Card } from "../../../shared/ui/surface";
import { useTeacherOptions } from "../../user/api/users";
import {
  useAdminClasses,
  useAllSubjects,
  useDeleteTeachingAssignment,
  useSaveTeachingAssignment,
  useSemesters,
  useTeachingAssignments,
} from "../api/academic";

function AssignmentDialog({
  semesterId,
  yearId,
  classId,
  item,
  onClose,
}: {
  semesterId: string;
  yearId: string;
  classId: string;
  item: TeachingAssignment | null;
  onClose: () => void;
}) {
  const classes = useAdminClasses(yearId);
  const subjects = useAllSubjects();
  const teachers = useTeacherOptions();
  const save = useSaveTeachingAssignment();
  const [chosenClass, setChosenClass] = useState(item?.class_id ?? classId);
  const [subjectId, setSubjectId] = useState(item?.subject_id ?? "");
  const [teacherId, setTeacherId] = useState(item?.teacher_id ?? "");
  const ready = chosenClass !== "" && subjectId !== "" && teacherId !== "";
  const submit = () =>
    save.mutate(
      item
        ? { id: item.id, teacher_id: teacherId }
        : { semester_id: semesterId, class_id: chosenClass, subject_id: subjectId, teacher_id: teacherId },
      { onSuccess: onClose },
    );
  return (
    <Dialog
      open
      title={item ? t("teaching.edit") : t("teaching.add")}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t("ui.cancel")}</Button>
          <Button variant="primary" disabled={!ready || save.isPending} onClick={submit}>
            {save.isPending ? t("ui.saving") : t("ui.save")}
          </Button>
        </>
      }
    >
      {classes.isPending || subjects.isPending || teachers.isPending ? (
        <Loading />
      ) : (
        <div className="flex flex-col gap-4">
          <SelectField
            label={t("teaching.class")}
            value={chosenClass}
            disabled={item !== null}
            onChange={(event) => setChosenClass(event.target.value)}
          >
            <option value="">{t("teaching.choose")}</option>
            {(classes.data ?? []).map((option) => (
              <option key={option.id} value={option.id}>
                {option.name}
              </option>
            ))}
          </SelectField>
          <SelectField
            label={t("teaching.subject")}
            value={subjectId}
            disabled={item !== null}
            onChange={(event) => setSubjectId(event.target.value)}
          >
            <option value="">{t("teaching.choose")}</option>
            {(subjects.data ?? []).map((option) => (
              <option key={option.id} value={option.id}>
                {option.name}
              </option>
            ))}
          </SelectField>
          <SelectField
            label={t("teaching.teacher")}
            value={teacherId}
            onChange={(event) => setTeacherId(event.target.value)}
          >
            <option value="">{t("teaching.choose")}</option>
            {(teachers.data ?? []).map((option) => (
              <option key={option.id} value={option.id}>
                {option.full_name}
              </option>
            ))}
          </SelectField>
          {!item && <p className="text-sm text-muted">{t("teaching.creates_classroom")}</p>}
          {save.isError && <Alert tone="danger">{errorMessage(save.error)}</Alert>}
        </div>
      )}
    </Dialog>
  );
}

export default function TeachingPage() {
  const semesters = useSemesters();
  const sorted = [...(semesters.data ?? [])].sort((a, b) => b.starts_on.localeCompare(a.starts_on));
  const [chosenSemester, setChosenSemester] = useState("");
  const semesterId = chosenSemester || (sorted.find((item) => item.is_active) ?? sorted[0])?.id || "";
  const semester = sorted.find((item) => item.id === semesterId);
  const classes = useAdminClasses(semester?.academic_year_id ?? "");
  const [classId, setClassId] = useState("");
  const assignments = useTeachingAssignments(semesterId, classId);
  const remove = useDeleteTeachingAssignment();
  const [editing, setEditing] = useState<TeachingAssignment | "new" | null>(null);
  const [deleting, setDeleting] = useState<TeachingAssignment | null>(null);
  const closeDelete = () => {
    remove.reset();
    setDeleting(null);
  };

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t("nav.teaching")}
        description={t("teaching.page_intro")}
        actions={
          semester ? (
            <Button variant="primary" icon="plus" onClick={() => setEditing("new")}>
              {t("teaching.add")}
            </Button>
          ) : undefined
        }
      />
      {semesters.isPending ? (
        <Loading />
      ) : !semester ? (
        <EmptyState icon="calendar" title={t("teaching.no_semester")} />
      ) : (
        <>
          <Card className="grid gap-2.5 p-3 sm:grid-cols-2 md:p-4 lg:flex">
            <SelectField
              hideLabel
              label={t("academic.term")}
              value={semesterId}
              onChange={(event) => {
                setChosenSemester(event.target.value);
                setClassId("");
              }}
              wrapperClassName="lg:w-72"
            >
              {sorted.map((item) => (
                <option key={item.id} value={item.id}>
                  {t("academic.semester_label", { year: item.academic_year_name, term: item.term })}
                </option>
              ))}
            </SelectField>
            <SelectField
              hideLabel
              label={t("teaching.class")}
              value={classId}
              onChange={(event) => setClassId(event.target.value)}
              wrapperClassName="lg:w-56"
            >
              <option value="">{t("teaching.all_classes")}</option>
              {(classes.data ?? []).map((option) => (
                <option key={option.id} value={option.id}>
                  {option.name}
                </option>
              ))}
            </SelectField>
          </Card>
          <QueryView query={assignments}>
            {(items) =>
              items.length === 0 ? (
                <EmptyState icon="book" title={t("teaching.empty")} />
              ) : (
                <Card className="p-2">
                  <ul className="flex flex-col divide-y divide-line">
                    {[...items]
                      .sort(
                        (a, b) =>
                          a.class_name.localeCompare(b.class_name, "id") ||
                          a.subject_name.localeCompare(b.subject_name, "id"),
                      )
                      .map((item) => (
                        <li key={item.id} className="flex items-center gap-3 px-3 py-2.5">
                          <div className="min-w-0 flex-1">
                            <p className="truncate font-semibold">{item.subject_name}</p>
                            <p className="truncate text-sm text-muted">
                              <span className="font-bold text-brand-text">{item.class_name}</span>
                              {" · "}
                              {item.teacher_name}
                            </p>
                          </div>
                          <IconButton
                            icon="edit"
                            label={t("teaching.change_teacher")}
                            onClick={() => setEditing(item)}
                          />
                          <IconButton icon="trash" label={t("ui.delete")} onClick={() => setDeleting(item)} />
                        </li>
                      ))}
                  </ul>
                </Card>
              )
            }
          </QueryView>
        </>
      )}
      {editing !== null && semester && (
        <AssignmentDialog
          semesterId={semester.id}
          yearId={semester.academic_year_id}
          classId={classId}
          item={editing === "new" ? null : editing}
          onClose={() => setEditing(null)}
        />
      )}
      <ConfirmDialog
        open={deleting !== null}
        danger
        title={t("teaching.delete")}
        message={
          remove.isError
            ? errorMessage(remove.error)
            : t("teaching.delete_body", {
                subject: deleting?.subject_name ?? "",
                class: deleting?.class_name ?? "",
              })
        }
        confirmLabel={t("ui.delete")}
        pending={remove.isPending}
        error={remove.error}
        onConfirm={() => deleting && remove.mutate(deleting.id, { onSuccess: closeDelete })}
        onClose={closeDelete}
      />
    </div>
  );
}
