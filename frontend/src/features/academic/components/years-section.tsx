import { useState } from "react";

import type { AcademicYear, Semester } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { formatPlainShortDate } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button, IconButton } from "../../../shared/ui/button";
import { EmptyState, Loading } from "../../../shared/ui/feedback";
import { ConfirmDialog } from "../../../shared/ui/layout";
import { Alert, Badge, Card } from "../../../shared/ui/surface";
import {
  useAcademicYears,
  useDeleteAcademicYear,
  useDeleteSemester,
  useSemesterAction,
  useSemesters,
} from "../api/academic";
import { CopyAssignmentsDialog } from "./copy-assignments-dialog";
import { SemesterDialog, UnlockGradesDialog, YearDialog } from "./year-dialogs";

type Pending =
  | { kind: "year"; year: AcademicYear | "new" }
  | { kind: "semester"; yearId: string; semester: Semester | null }
  | { kind: "delete-year"; year: AcademicYear }
  | { kind: "delete-semester"; semester: Semester }
  | { kind: "activate"; semester: Semester }
  | { kind: "lock"; semester: Semester }
  | { kind: "unlock"; semester: Semester }
  | { kind: "copy"; semester: Semester };

function dateRange(from: string, to: string): string {
  return t("academic.date_range", { from: formatPlainShortDate(from), to: formatPlainShortDate(to) });
}

function SemesterRow({ semester, onAction }: { semester: Semester; onAction: (pending: Pending) => void }) {
  const icons = (
    <>
      <IconButton
        icon="edit"
        label={t("ui.edit")}
        onClick={() => onAction({ kind: "semester", yearId: semester.academic_year_id, semester })}
      />
      {!semester.is_active && (
        <IconButton
          icon="trash"
          label={t("ui.delete")}
          onClick={() => onAction({ kind: "delete-semester", semester })}
        />
      )}
    </>
  );
  return (
    <li className="flex flex-col gap-3 px-4 py-3 sm:flex-row sm:items-center">
      <div className="flex min-w-0 flex-1 items-start gap-2">
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-2">
            <p className="font-bold">{t("academic.term_n", { term: semester.term })}</p>
            {semester.is_active && <Badge tone="ok">{t("academic.active")}</Badge>}
            {semester.grades_locked_at && <Badge tone="warn">{t("academic.grades_locked")}</Badge>}
            {semester.snapshot_pending > 0 && (
              <Badge tone="info">
                {t("academic.snapshot_pending", { count: semester.snapshot_pending })}
              </Badge>
            )}
          </div>
          <p className="text-sm text-muted">{dateRange(semester.starts_on, semester.ends_on)}</p>
        </div>
        <div className="-mt-1.5 -mr-2 flex sm:hidden">{icons}</div>
      </div>
      <div className="grid grid-cols-2 gap-2 sm:flex sm:items-center sm:gap-1.5">
        {!semester.is_active && (
          <Button size="sm" className="col-span-2" onClick={() => onAction({ kind: "activate", semester })}>
            {t("academic.activate")}
          </Button>
        )}
        <Button size="sm" icon="refresh" onClick={() => onAction({ kind: "copy", semester })}>
          {t("academic.copy_assignments")}
        </Button>
        {semester.grades_locked_at ? (
          <Button size="sm" icon="unlock" onClick={() => onAction({ kind: "unlock", semester })}>
            {t("academic.unlock_grades")}
          </Button>
        ) : (
          <Button size="sm" icon="lock" onClick={() => onAction({ kind: "lock", semester })}>
            {t("academic.lock_grades")}
          </Button>
        )}
        <div className="hidden sm:flex">{icons}</div>
      </div>
    </li>
  );
}

export function YearsSection() {
  const years = useAcademicYears();
  const semesters = useSemesters();
  const deleteYear = useDeleteAcademicYear();
  const deleteSemester = useDeleteSemester();
  const action = useSemesterAction();
  const [pending, setPending] = useState<Pending | null>(null);
  const close = () => {
    deleteYear.reset();
    deleteSemester.reset();
    action.reset();
    setPending(null);
  };
  const allSemesters = semesters.data ?? [];
  const yearIcons = (year: AcademicYear, semesterCount: number) => (
    <>
      <IconButton icon="edit" label={t("ui.edit")} onClick={() => setPending({ kind: "year", year })} />
      {semesterCount === 0 && (
        <IconButton
          icon="trash"
          label={t("ui.delete")}
          onClick={() => setPending({ kind: "delete-year", year })}
        />
      )}
    </>
  );
  const confirmError = deleteYear.error ?? deleteSemester.error ?? action.error;

  if (years.isPending || semesters.isPending) {
    return <Loading />;
  }
  return (
    <div className="flex flex-col gap-4">
      <div className="flex sm:justify-end">
        <Button
          variant="primary"
          icon="plus"
          className="w-full sm:w-auto"
          onClick={() => setPending({ kind: "year", year: "new" })}
        >
          {t("academic.add_year")}
        </Button>
      </div>
      {(years.data ?? []).length === 0 && <EmptyState icon="calendar" title={t("academic.no_years")} />}
      {(years.data ?? []).map((year) => {
        const items = allSemesters
          .filter((semester) => semester.academic_year_id === year.id)
          .sort((a, b) => a.term - b.term);
        return (
          <Card key={year.id} className="overflow-hidden">
            <div className="flex flex-col gap-3 border-b border-line px-4 py-3 sm:flex-row sm:items-center">
              <div className="flex min-w-0 flex-1 items-start gap-2">
                <div className="min-w-0 flex-1">
                  <h3 className="text-lg font-extrabold text-brand-text">{year.name}</h3>
                  <p className="text-sm text-muted">{dateRange(year.starts_on, year.ends_on)}</p>
                </div>
                <div className="-mt-1 -mr-2 flex sm:hidden">{yearIcons(year, items.length)}</div>
              </div>
              <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:gap-1.5">
                {items.length < 2 && (
                  <Button
                    size="sm"
                    icon="plus"
                    onClick={() => setPending({ kind: "semester", yearId: year.id, semester: null })}
                  >
                    {t("academic.add_semester")}
                  </Button>
                )}
                <div className="hidden sm:flex">{yearIcons(year, items.length)}</div>
              </div>
            </div>
            {items.length === 0 ? (
              <p className="px-4 py-3 text-sm text-muted">{t("academic.no_semesters")}</p>
            ) : (
              <ul className="flex flex-col divide-y divide-line">
                {items.map((semester) => (
                  <SemesterRow key={semester.id} semester={semester} onAction={setPending} />
                ))}
              </ul>
            )}
          </Card>
        );
      })}

      {pending?.kind === "year" && <YearDialog year={pending.year} onClose={close} />}
      {pending?.kind === "semester" && (
        <SemesterDialog yearId={pending.yearId} semester={pending.semester} onClose={close} />
      )}
      {pending?.kind === "unlock" && <UnlockGradesDialog semester={pending.semester} onClose={close} />}
      {pending?.kind === "copy" && (
        <CopyAssignmentsDialog target={pending.semester} semesters={allSemesters} onClose={close} />
      )}
      {pending?.kind === "delete-year" && (
        <ConfirmDialog
          open
          danger
          title={t("academic.delete_year")}
          message={
            confirmError
              ? errorMessage(confirmError)
              : t("academic.delete_year_body", { name: pending.year.name })
          }
          confirmLabel={t("ui.delete")}
          pending={deleteYear.isPending}
          error={deleteYear.error}
          onConfirm={() => deleteYear.mutate(pending.year.id, { onSuccess: close })}
          onClose={close}
        />
      )}
      {pending?.kind === "delete-semester" && (
        <ConfirmDialog
          open
          danger
          title={t("academic.delete_semester")}
          message={confirmError ? errorMessage(confirmError) : t("academic.delete_semester_body")}
          confirmLabel={t("ui.delete")}
          pending={deleteSemester.isPending}
          error={deleteSemester.error}
          onConfirm={() => deleteSemester.mutate(pending.semester.id, { onSuccess: close })}
          onClose={close}
        />
      )}
      {pending?.kind === "activate" && (
        <ConfirmDialog
          open
          title={t("academic.activate")}
          message={confirmError ? errorMessage(confirmError) : t("academic.activate_body")}
          confirmLabel={t("academic.activate")}
          pending={action.isPending}
          error={action.error}
          onConfirm={() =>
            action.mutate({ id: pending.semester.id, action: { kind: "activate" } }, { onSuccess: close })
          }
          onClose={close}
        />
      )}
      {pending?.kind === "lock" && (
        <ConfirmDialog
          open
          title={t("academic.lock_grades")}
          message={confirmError ? errorMessage(confirmError) : t("academic.lock_body")}
          confirmLabel={t("academic.lock_confirm")}
          pending={action.isPending}
          error={action.error}
          onConfirm={() =>
            action.mutate({ id: pending.semester.id, action: { kind: "lock" } }, { onSuccess: close })
          }
          onClose={close}
        />
      )}
      {action.isError && pending === null && <Alert tone="danger">{errorMessage(action.error)}</Alert>}
    </div>
  );
}
