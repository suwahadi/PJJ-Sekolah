import { useState } from "react";

import type { AcademicYear, Semester } from "../../../shared/api/types";
import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { SelectField, TextAreaField, TextField } from "../../../shared/ui/field";
import { Dialog } from "../../../shared/ui/layout";
import { Alert } from "../../../shared/ui/surface";
import { useSaveAcademicYear, useSaveSemester, useSemesterAction } from "../api/academic";

function DialogFooter({ pending, onClose, form }: { pending: boolean; onClose: () => void; form: string }) {
  return (
    <>
      <Button onClick={onClose}>{t("ui.cancel")}</Button>
      <Button type="submit" form={form} variant="primary" icon="check" disabled={pending}>
        {pending ? t("ui.saving") : t("ui.save")}
      </Button>
    </>
  );
}

export function YearDialog({ year, onClose }: { year: AcademicYear | "new"; onClose: () => void }) {
  const save = useSaveAcademicYear();
  const current = year === "new" ? null : year;
  const [name, setName] = useState(current?.name ?? "");
  const [startsOn, setStartsOn] = useState(current?.starts_on ?? "");
  const [endsOn, setEndsOn] = useState(current?.ends_on ?? "");
  const submit = () =>
    save.mutate(
      { id: current?.id, body: { name: name.trim(), starts_on: startsOn, ends_on: endsOn } },
      { onSuccess: onClose },
    );
  return (
    <Dialog
      open
      title={current ? t("academic.edit_year") : t("academic.add_year")}
      onClose={onClose}
      footer={<DialogFooter pending={save.isPending} onClose={onClose} form="year-form" />}
    >
      <form
        id="year-form"
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          submit();
        }}
      >
        <TextField
          label={t("academic.year_name")}
          hint={t("academic.year_name_hint")}
          value={name}
          onChange={(event) => setName(event.target.value)}
          error={fieldError(save.error, "name")}
          required
        />
        <div className="grid gap-4 sm:grid-cols-2">
          <TextField
            type="date"
            label={t("academic.starts_on")}
            value={startsOn}
            onChange={(event) => setStartsOn(event.target.value)}
            error={fieldError(save.error, "starts_on")}
            required
          />
          <TextField
            type="date"
            label={t("academic.ends_on")}
            value={endsOn}
            onChange={(event) => setEndsOn(event.target.value)}
            error={fieldError(save.error, "ends_on")}
            required
          />
        </div>
        {save.isError && <Alert tone="danger">{errorMessage(save.error)}</Alert>}
      </form>
    </Dialog>
  );
}

export function SemesterDialog({
  yearId,
  semester,
  onClose,
}: {
  yearId: string;
  semester: Semester | null;
  onClose: () => void;
}) {
  const save = useSaveSemester();
  const [term, setTerm] = useState<1 | 2>(semester?.term === 2 ? 2 : 1);
  const [startsOn, setStartsOn] = useState(semester?.starts_on ?? "");
  const [endsOn, setEndsOn] = useState(semester?.ends_on ?? "");
  const submit = () =>
    save.mutate(
      {
        id: semester?.id,
        body: { academic_year_id: yearId, term, starts_on: startsOn, ends_on: endsOn },
      },
      { onSuccess: onClose },
    );
  return (
    <Dialog
      open
      title={semester ? t("academic.edit_semester") : t("academic.add_semester")}
      onClose={onClose}
      footer={<DialogFooter pending={save.isPending} onClose={onClose} form="semester-form" />}
    >
      <form
        id="semester-form"
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          submit();
        }}
      >
        <SelectField
          label={t("academic.term")}
          value={term}
          disabled={semester !== null}
          onChange={(event) => setTerm(event.target.value === "2" ? 2 : 1)}
          error={fieldError(save.error, "term")}
        >
          <option value={1}>{t("academic.term_1")}</option>
          <option value={2}>{t("academic.term_2")}</option>
        </SelectField>
        <div className="grid gap-4 sm:grid-cols-2">
          <TextField
            type="date"
            label={t("academic.starts_on")}
            value={startsOn}
            onChange={(event) => setStartsOn(event.target.value)}
            error={fieldError(save.error, "starts_on")}
            required
          />
          <TextField
            type="date"
            label={t("academic.ends_on")}
            value={endsOn}
            onChange={(event) => setEndsOn(event.target.value)}
            error={fieldError(save.error, "ends_on")}
            required
          />
        </div>
        {save.isError && <Alert tone="danger">{errorMessage(save.error)}</Alert>}
      </form>
    </Dialog>
  );
}

export function UnlockGradesDialog({ semester, onClose }: { semester: Semester; onClose: () => void }) {
  const action = useSemesterAction();
  const [reason, setReason] = useState("");
  return (
    <Dialog
      open
      title={t("academic.unlock_grades")}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t("ui.cancel")}</Button>
          <Button
            variant="danger"
            icon="unlock"
            disabled={action.isPending || reason.trim() === ""}
            onClick={() =>
              action.mutate(
                { id: semester.id, action: { kind: "unlock", reason: reason.trim() } },
                { onSuccess: onClose },
              )
            }
          >
            {t("academic.unlock_grades")}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <p className="text-[15px] text-soft">{t("academic.unlock_body")}</p>
        <TextAreaField
          label={t("academic.unlock_reason")}
          value={reason}
          maxLength={500}
          rows={3}
          onChange={(event) => setReason(event.target.value)}
          error={fieldError(action.error, "reason")}
        />
        {action.isError && <Alert tone="danger">{errorMessage(action.error)}</Alert>}
      </div>
    </Dialog>
  );
}
