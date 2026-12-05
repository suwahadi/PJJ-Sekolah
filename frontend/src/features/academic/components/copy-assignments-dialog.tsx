import { useState } from "react";

import type { Semester } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { CheckboxField, SelectField } from "../../../shared/ui/field";
import { Dialog } from "../../../shared/ui/layout";
import { Alert } from "../../../shared/ui/surface";
import { useAdminClasses, useCopyAssignments } from "../api/academic";

function semesterLabel(semester: Semester): string {
  return t("academic.semester_label", { year: semester.academic_year_name, term: semester.term });
}

export function CopyAssignmentsDialog({
  target,
  semesters,
  onClose,
}: {
  target: Semester;
  semesters: Semester[];
  onClose: () => void;
}) {
  const sources = semesters.filter((item) => item.id !== target.id);
  const [sourceId, setSourceId] = useState(sources[0]?.id ?? "");
  const source = sources.find((item) => item.id === sourceId);
  const crossYear = source !== undefined && source.academic_year_id !== target.academic_year_id;
  const sourceClasses = useAdminClasses(source?.academic_year_id ?? "");
  const targetClasses = useAdminClasses(target.academic_year_id);
  const [mapping, setMapping] = useState<Record<string, string>>({});
  const [promote, setPromote] = useState(false);
  const copy = useCopyAssignments(target.id);

  const submit = () =>
    copy.mutate({
      source_semester_id: sourceId,
      ...(crossYear
        ? {
            class_map: Object.entries(mapping)
              .filter(([, to]) => to !== "")
              .map(([from, to]) => ({ from_class_id: from, to_class_id: to })),
            promote_students: promote,
          }
        : {}),
    });

  return (
    <Dialog
      open
      title={t("academic.copy_title", { semester: semesterLabel(target) })}
      onClose={onClose}
      footer={
        copy.isSuccess ? (
          <Button variant="primary" onClick={onClose}>
            {t("ui.close")}
          </Button>
        ) : (
          <>
            <Button onClick={onClose}>{t("ui.cancel")}</Button>
            <Button variant="primary" icon="refresh" disabled={!source || copy.isPending} onClick={submit}>
              {t("academic.copy_run")}
            </Button>
          </>
        )
      }
    >
      {copy.isSuccess ? (
        <Alert tone="ok">
          {t("academic.copy_done", {
            created: copy.data.created,
            skipped: copy.data.skipped,
            promoted: copy.data.promoted,
          })}
        </Alert>
      ) : (
        <div className="flex flex-col gap-4">
          <p className="text-[15px] text-soft">{t("academic.copy_body")}</p>
          {sources.length === 0 ? (
            <Alert tone="info">{t("academic.copy_no_source")}</Alert>
          ) : (
            <SelectField
              label={t("academic.copy_source")}
              value={sourceId}
              onChange={(event) => {
                setSourceId(event.target.value);
                setMapping({});
              }}
            >
              {sources.map((item) => (
                <option key={item.id} value={item.id}>
                  {semesterLabel(item)}
                </option>
              ))}
            </SelectField>
          )}
          {crossYear && (
            <div className="flex flex-col gap-3 rounded-xl border border-line p-4">
              <p className="font-bold">{t("academic.copy_map_title")}</p>
              <p className="text-sm text-muted">{t("academic.copy_map_hint")}</p>
              {(sourceClasses.data ?? []).map((from) => (
                <SelectField
                  key={from.id}
                  label={from.name}
                  value={mapping[from.id] ?? ""}
                  onChange={(event) => setMapping((prev) => ({ ...prev, [from.id]: event.target.value }))}
                >
                  <option value="">{t("academic.copy_skip_class")}</option>
                  {(targetClasses.data ?? []).map((to) => (
                    <option key={to.id} value={to.id}>
                      {to.name}
                    </option>
                  ))}
                </SelectField>
              ))}
              <CheckboxField
                label={t("academic.copy_promote")}
                checked={promote}
                onChange={(event) => setPromote(event.target.checked)}
              />
            </div>
          )}
          {copy.isError && <Alert tone="danger">{errorMessage(copy.error)}</Alert>}
        </div>
      )}
    </Dialog>
  );
}
