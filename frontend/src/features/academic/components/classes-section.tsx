import { useState } from "react";

import type { AcademicYear, SchoolClass } from "../../../shared/api/types";
import { usePublicSettings } from "../../../shared/hooks/use-branding";
import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button, IconButton } from "../../../shared/ui/button";
import { EmptyState, Loading, QueryView } from "../../../shared/ui/feedback";
import { SelectField, TextField } from "../../../shared/ui/field";
import { ConfirmDialog, Dialog } from "../../../shared/ui/layout";
import { Alert, Badge, Card } from "../../../shared/ui/surface";
import { useTeacherOptions } from "../../user/api/users";
import {
  useAcademicYears,
  useAdminClasses,
  useDeleteClass,
  useMajors,
  useSaveClass,
  useSemesters,
  useSetHomeroom,
} from "../api/academic";
import { gradeLevels, hasMajors } from "../lib/levels";

function ClassDialog({
  yearId,
  item,
  onClose,
}: {
  yearId: string;
  item: SchoolClass | null;
  onClose: () => void;
}) {
  const settings = usePublicSettings();
  const level = settings.data?.["academic.level"];
  const levels = gradeLevels(level);
  const majors = useMajors();
  const save = useSaveClass();
  const [grade, setGrade] = useState(item?.grade_level ?? levels[0] ?? 1);
  const [majorId, setMajorId] = useState(item?.major_id ?? "");
  const [name, setName] = useState(item?.name ?? "");
  return (
    <Dialog
      open
      title={item ? t("academic.edit_class") : t("academic.add_class")}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t("ui.cancel")}</Button>
          <Button type="submit" form="class-form" variant="primary" icon="check" disabled={save.isPending}>
            {save.isPending ? t("ui.saving") : t("ui.save")}
          </Button>
        </>
      }
    >
      <form
        id="class-form"
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          save.mutate(
            {
              id: item?.id,
              body: {
                academic_year_id: item?.academic_year_id ?? yearId,
                grade_level: grade,
                major_id: hasMajors(level) && majorId ? majorId : null,
                name: name.trim(),
              },
            },
            { onSuccess: onClose },
          );
        }}
      >
        <SelectField
          label={t("academic.grade_level")}
          value={grade}
          onChange={(event) => setGrade(Number(event.target.value))}
          error={fieldError(save.error, "grade_level")}
        >
          {levels.map((value) => (
            <option key={value} value={value}>
              {t("academic.grade_n", { grade: value })}
            </option>
          ))}
        </SelectField>
        {hasMajors(level) && (
          <SelectField
            label={t("academic.major")}
            value={majorId}
            onChange={(event) => setMajorId(event.target.value)}
            error={fieldError(save.error, "major_id")}
          >
            <option value="">{t("academic.no_major")}</option>
            {(majors.data ?? []).map((major) => (
              <option key={major.id} value={major.id}>
                {major.name}
              </option>
            ))}
          </SelectField>
        )}
        <TextField
          label={t("academic.class_name")}
          hint={t("academic.class_name_hint")}
          value={name}
          onChange={(event) => setName(event.target.value)}
          error={fieldError(save.error, "name")}
          required
        />
        {save.isError && <Alert tone="danger">{errorMessage(save.error)}</Alert>}
      </form>
    </Dialog>
  );
}

function HomeroomDialog({ item, onClose }: { item: SchoolClass; onClose: () => void }) {
  const teachers = useTeacherOptions();
  const assign = useSetHomeroom();
  const [teacherId, setTeacherId] = useState(item.homeroom_teacher_id ?? "");
  return (
    <Dialog
      open
      title={t("academic.homeroom_title", { name: item.name })}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t("ui.cancel")}</Button>
          <Button
            variant="primary"
            icon="check"
            disabled={assign.isPending}
            onClick={() =>
              assign.mutate({ classId: item.id, teacherId: teacherId || null }, { onSuccess: onClose })
            }
          >
            {t("ui.save")}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        {teachers.isPending ? (
          <Loading />
        ) : (
          <SelectField
            label={t("academic.homeroom_teacher")}
            value={teacherId}
            onChange={(event) => setTeacherId(event.target.value)}
          >
            <option value="">{t("academic.no_homeroom")}</option>
            {(teachers.data ?? []).map((teacher) => (
              <option key={teacher.id} value={teacher.id}>
                {teacher.full_name}
              </option>
            ))}
          </SelectField>
        )}
        {assign.isError && <Alert tone="danger">{errorMessage(assign.error)}</Alert>}
      </div>
    </Dialog>
  );
}

function defaultYear(years: AcademicYear[], activeYearId: string | undefined): string {
  return activeYearId ?? years[0]?.id ?? "";
}

export function ClassesSection() {
  const years = useAcademicYears();
  const semesters = useSemesters();
  const activeYearId = semesters.data?.find((semester) => semester.is_active)?.academic_year_id;
  const [chosenYear, setChosenYear] = useState("");
  const yearId = chosenYear || defaultYear(years.data ?? [], activeYearId);
  const classes = useAdminClasses(yearId);
  const remove = useDeleteClass();
  const [editing, setEditing] = useState<SchoolClass | "new" | null>(null);
  const [homeroom, setHomeroom] = useState<SchoolClass | null>(null);
  const [deleting, setDeleting] = useState<SchoolClass | null>(null);
  const closeDelete = () => {
    remove.reset();
    setDeleting(null);
  };

  if (years.isPending || semesters.isPending) {
    return <Loading />;
  }
  if ((years.data ?? []).length === 0) {
    return <EmptyState icon="calendar" title={t("academic.no_years")} />;
  }
  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-end gap-3">
        <SelectField
          label={t("academic.year")}
          value={yearId}
          onChange={(event) => setChosenYear(event.target.value)}
          wrapperClassName="w-full sm:w-64"
        >
          {(years.data ?? []).map((year) => (
            <option key={year.id} value={year.id}>
              {year.name}
            </option>
          ))}
        </SelectField>
        <Button variant="primary" icon="plus" className="sm:ml-auto" onClick={() => setEditing("new")}>
          {t("academic.add_class")}
        </Button>
      </div>
      <QueryView query={classes}>
        {(items) =>
          items.length === 0 ? (
            <EmptyState icon="users" title={t("academic.no_classes")} />
          ) : (
            <div className="grid gap-3 md:grid-cols-2">
              {[...items]
                .sort((a, b) => a.grade_level - b.grade_level || a.name.localeCompare(b.name, "id"))
                .map((item) => (
                  <Card key={item.id} className="flex flex-col gap-3 p-4">
                    <div className="flex items-start gap-3">
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <p className="text-lg font-extrabold text-brand-text">{item.name}</p>
                          {item.major_code && <Badge tone="brand">{item.major_code}</Badge>}
                        </div>
                        <p className="text-sm text-muted">
                          {t("academic.class_meta", { grade: item.grade_level, count: item.student_count })}
                        </p>
                      </div>
                      <IconButton icon="edit" label={t("ui.edit")} onClick={() => setEditing(item)} />
                      <IconButton icon="trash" label={t("ui.delete")} onClick={() => setDeleting(item)} />
                    </div>
                    <div className="flex flex-wrap items-center gap-2 border-t border-line pt-3">
                      <span className="min-w-0 flex-1 text-[15px]">
                        <span className="text-muted">{t("academic.homeroom_teacher")}: </span>
                        <span className="font-semibold">
                          {item.homeroom_teacher_name ?? t("academic.no_homeroom")}
                        </span>
                      </span>
                      <Button size="sm" icon="user" onClick={() => setHomeroom(item)}>
                        {t("academic.set_homeroom")}
                      </Button>
                    </div>
                  </Card>
                ))}
            </div>
          )
        }
      </QueryView>
      {editing !== null && (
        <ClassDialog
          yearId={yearId}
          item={editing === "new" ? null : editing}
          onClose={() => setEditing(null)}
        />
      )}
      {homeroom && <HomeroomDialog item={homeroom} onClose={() => setHomeroom(null)} />}
      <ConfirmDialog
        open={deleting !== null}
        danger
        title={t("academic.delete_class")}
        message={
          remove.isError
            ? errorMessage(remove.error)
            : t("academic.delete_named", { name: deleting?.name ?? "" })
        }
        confirmLabel={t("ui.delete")}
        pending={remove.isPending}
        onConfirm={() => deleting && remove.mutate(deleting.id, { onSuccess: closeDelete })}
        onClose={closeDelete}
      />
    </div>
  );
}
