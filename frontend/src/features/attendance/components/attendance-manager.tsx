import { useState } from "react";

import type { AttendanceStatus } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { Loading } from "../../../shared/ui/feedback";
import { DateTimeField } from "../../../shared/ui/form";
import { ConfirmDialog, Dialog } from "../../../shared/ui/layout";
import { Alert, Badge, Card, CardTitle } from "../../../shared/ui/surface";
import {
  useCloseAttendance,
  useMeetingAttendance,
  useOpenAttendance,
  useSetAttendance,
} from "../api/attendance";
import { attendanceLabel } from "./attendance-status";

const STATUSES: AttendanceStatus[] = ["present", "excused", "sick", "absent"];

function OpenDialog({ meetingId, open, onClose }: { meetingId: string; open: boolean; onClose: () => void }) {
  const start = useOpenAttendance(meetingId);
  const [opensAt, setOpensAt] = useState("");
  const [closesAt, setClosesAt] = useState("");
  const submit = () =>
    start.mutate(
      { ...(opensAt ? { opens_at: opensAt } : {}), ...(closesAt ? { closes_at: closesAt } : {}) },
      { onSuccess: onClose },
    );
  return (
    <Dialog
      open={open}
      title={t("attendance.open_title")}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t("ui.cancel")}</Button>
          <Button variant="primary" onClick={submit} disabled={start.isPending}>
            {t("attendance.open_action")}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <p className="text-base text-muted">{t("attendance.open_hint")}</p>
        <DateTimeField label={t("attendance.opens_at")} value={opensAt} onChange={setOpensAt} />
        <DateTimeField label={t("attendance.closes_at")} value={closesAt} onChange={setClosesAt} />
        {start.isError && <Alert tone="danger">{errorMessage(start.error)}</Alert>}
      </div>
    </Dialog>
  );
}

export function AttendanceManager({ meetingId }: { meetingId: string }) {
  const attendance = useMeetingAttendance(meetingId);
  const close = useCloseAttendance(meetingId);
  const change = useSetAttendance(meetingId);
  const [opening, setOpening] = useState(false);
  const [closing, setClosing] = useState(false);
  const [saving, setSaving] = useState<Set<string>>(() => new Set());

  if (attendance.isPending) {
    return (
      <Card className="p-5">
        <Loading />
      </Card>
    );
  }
  const view = attendance.data;
  if (!view) {
    return (
      <Card className="flex flex-col gap-3 p-5">
        <CardTitle icon="attendance">{t("attendance.title")}</CardTitle>
        <p className="text-base text-muted">{t("attendance.none_yet")}</p>
        <Button variant="primary" icon="plus" onClick={() => setOpening(true)} className="w-full">
          {t("attendance.open_action")}
        </Button>
        <OpenDialog meetingId={meetingId} open={opening} onClose={() => setOpening(false)} />
      </Card>
    );
  }
  const roster = view.roster ?? [];
  const setStatus = (studentId: string, status: AttendanceStatus) => {
    setSaving((current) => new Set(current).add(studentId));
    change
      .mutateAsync({ sessionId: view.session.id, studentId, change: { status } })
      .catch(() => undefined)
      .finally(() =>
        setSaving((current) => {
          const next = new Set(current);
          next.delete(studentId);
          return next;
        }),
      );
  };
  const present = roster.filter((entry) => entry.record?.status === "present").length;
  return (
    <Card className="flex flex-col gap-4 p-5">
      <CardTitle
        icon="attendance"
        action={
          <Badge tone={view.is_open ? "ok" : "neutral"}>
            {view.is_open ? t("attendance.state_open") : t("attendance.state_closed")}
          </Badge>
        }
      >
        {t("attendance.title")}
      </CardTitle>
      <p className="text-sm text-muted">
        {t("attendance.window", {
          opens: formatDateTime(view.session.opens_at),
          closes: formatDateTime(view.session.closes_at),
        })}
      </p>
      <p className="text-base font-semibold">
        {t("attendance.present_count", { count: present, total: roster.length })}
      </p>
      {change.isError && <Alert tone="danger">{errorMessage(change.error)}</Alert>}
      <ul className="flex flex-col divide-y divide-line">
        {roster.map((entry) => (
          <li key={entry.student_id} className="flex flex-wrap items-center gap-2 py-2.5">
            <span className="min-w-0 flex-1 text-base font-semibold">{entry.student_name}</span>
            <label className="sr-only" htmlFor={`att-${entry.student_id}`}>
              {t("attendance.status_for", { name: entry.student_name })}
            </label>
            <select
              id={`att-${entry.student_id}`}
              value={entry.record?.status ?? ""}
              disabled={saving.has(entry.student_id)}
              onChange={(event) => setStatus(entry.student_id, event.target.value as AttendanceStatus)}
              className="min-h-11 rounded-xl border border-line-strong bg-white px-3 text-base"
            >
              <option value="" disabled>
                {t("attendance.not_recorded")}
              </option>
              {STATUSES.map((status) => (
                <option key={status} value={status}>
                  {t(attendanceLabel[status])}
                </option>
              ))}
            </select>
          </li>
        ))}
      </ul>
      {!view.session.finalized_at && (
        <Button icon="lock" onClick={() => setClosing(true)} className="w-full">
          {t("attendance.close_action")}
        </Button>
      )}
      <ConfirmDialog
        open={closing}
        title={t("attendance.close_action")}
        message={t("attendance.close_confirm")}
        confirmLabel={t("attendance.close_action")}
        pending={close.isPending}
        error={close.error}
        onConfirm={() => close.mutate(view.session.id, { onSuccess: () => setClosing(false) })}
        onClose={() => setClosing(false)}
      />
    </Card>
  );
}
