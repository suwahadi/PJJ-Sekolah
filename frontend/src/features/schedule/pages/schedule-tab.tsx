import { useState } from "react";

import type { Schedule } from "../../../shared/api/types";
import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { formatClockTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { SelectField, TextField } from "../../../shared/ui/field";
import { ConfirmDialog, Dialog } from "../../../shared/ui/layout";
import { Alert, Card } from "../../../shared/ui/surface";
import { useClassroomContext } from "../../classroom/components/classroom-context";
import { useClassroomSchedules, useDeleteSchedule, useSaveSchedule } from "../api/schedules";
import { WEEKDAYS, weekdayLabel } from "../lib/weekday";

function ScheduleDialog({
  classroomId,
  schedule,
  onClose,
}: {
  classroomId: string;
  schedule: Schedule | null;
  onClose: () => void;
}) {
  const save = useSaveSchedule(classroomId);
  const [weekday, setWeekday] = useState(String(schedule?.weekday ?? 1));
  const [start, setStart] = useState(schedule?.start_time.slice(0, 5) ?? "");
  const [end, setEnd] = useState(schedule?.end_time.slice(0, 5) ?? "");
  const [url, setUrl] = useState(schedule?.meeting_url ?? "");
  const submit = () =>
    save.mutate(
      {
        ...(schedule ? { id: schedule.id } : {}),
        body: {
          weekday: Number(weekday),
          start_time: start,
          end_time: end,
          ...(url.trim() ? { meeting_url: url.trim() } : {}),
        },
      },
      { onSuccess: onClose },
    );
  return (
    <Dialog
      open
      title={schedule ? t("schedule.edit_title") : t("schedule.create_title")}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t("ui.cancel")}</Button>
          <Button variant="primary" onClick={submit} disabled={save.isPending}>
            {t("ui.save")}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <SelectField
          label={t("schedule.weekday")}
          value={weekday}
          onChange={(event) => setWeekday(event.target.value)}
          error={fieldError(save.error, "weekday")}
        >
          {WEEKDAYS.map((day) => (
            <option key={day} value={day}>
              {weekdayLabel(day)}
            </option>
          ))}
        </SelectField>
        <div className="grid grid-cols-2 gap-3">
          <TextField
            type="time"
            label={t("schedule.start")}
            value={start}
            onChange={(event) => setStart(event.target.value)}
            error={fieldError(save.error, "start_time")}
          />
          <TextField
            type="time"
            label={t("schedule.end")}
            value={end}
            onChange={(event) => setEnd(event.target.value)}
            error={fieldError(save.error, "end_time")}
          />
        </div>
        <TextField
          type="url"
          inputMode="url"
          label={t("schedule.meeting_url")}
          hint={t("schedule.meeting_url_hint")}
          value={url}
          onChange={(event) => setUrl(event.target.value)}
          error={fieldError(save.error, "meeting_url")}
        />
        {save.isError && !fieldError(save.error, "start_time") && (
          <Alert tone="danger">{errorMessage(save.error)}</Alert>
        )}
      </div>
    </Dialog>
  );
}

export default function ScheduleTab() {
  const { classroom } = useClassroomContext();
  const schedules = useClassroomSchedules(classroom.id);
  const remove = useDeleteSchedule(classroom.id);
  const [editing, setEditing] = useState<Schedule | null | undefined>(undefined);
  const [target, setTarget] = useState<Schedule | null>(null);
  return (
    <div className="flex flex-col gap-4">
      <div className="flex justify-end">
        <Button variant="primary" icon="plus" onClick={() => setEditing(null)} className="w-full sm:w-auto">
          {t("schedule.create_title")}
        </Button>
      </div>
      <QueryView query={schedules}>
        {(items) =>
          items.length === 0 ? (
            <EmptyState icon="calendar" title={t("schedule.none_for_classroom")} />
          ) : (
            <Card className="p-2">
              <ul className="flex flex-col divide-y divide-line">
                {[...items]
                  .sort((a, b) => a.weekday - b.weekday || a.start_time.localeCompare(b.start_time))
                  .map((item) => (
                    <li key={item.id} className="flex flex-wrap items-center gap-3 px-3 py-3">
                      <div className="min-w-0 flex-1">
                        <p className="font-bold">
                          {t("schedule.slot", {
                            day: weekdayLabel(item.weekday),
                            start: formatClockTime(item.start_time),
                            end: formatClockTime(item.end_time),
                          })}
                        </p>
                        {item.meeting_url && (
                          <p className="truncate text-sm text-muted">{item.meeting_url}</p>
                        )}
                      </div>
                      <Button size="sm" icon="edit" onClick={() => setEditing(item)}>
                        {t("ui.edit")}
                      </Button>
                      <Button size="sm" variant="ghost" icon="trash" onClick={() => setTarget(item)}>
                        {t("ui.delete")}
                      </Button>
                    </li>
                  ))}
              </ul>
            </Card>
          )
        }
      </QueryView>
      {editing !== undefined && (
        <ScheduleDialog classroomId={classroom.id} schedule={editing} onClose={() => setEditing(undefined)} />
      )}
      <ConfirmDialog
        open={target !== null}
        title={t("schedule.delete_title")}
        message={t("schedule.delete_confirm")}
        confirmLabel={t("ui.delete")}
        danger
        pending={remove.isPending}
        error={remove.error}
        onConfirm={() => target && remove.mutate(target.id, { onSuccess: () => setTarget(null) })}
        onClose={() => setTarget(null)}
      />
    </div>
  );
}
