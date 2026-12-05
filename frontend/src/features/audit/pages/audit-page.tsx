import { type FormEvent, useState } from "react";

import type { AuditLog } from "../../../shared/api/types";
import { formatDateTime, fromDateTimeInput } from "../../../shared/lib/format";
import { t, tOr } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { EmptyState, Loading } from "../../../shared/ui/feedback";
import { SelectField, TextField } from "../../../shared/ui/field";
import { Dialog, PageHeader } from "../../../shared/ui/layout";
import { Badge, Card } from "../../../shared/ui/surface";
import { type AuditFilter, useAuditLogs } from "../api/audit";

const ENTITIES = [
  "user",
  "setting",
  "semester",
  "class",
  "enrollment",
  "import",
  "classroom",
  "attendance_record",
  "submission",
  "final_grade",
  "quiz_attempt",
  "backup",
];

const emptyFilter: AuditFilter = { entity: "", action: "", from: "", to: "" };

function actionLabel(action: string): string {
  return tOr(`audit.action.${action}`, action);
}

function entityLabel(entity: string): string {
  return tOr(`audit.entity.${entity}`, entity);
}

function actorLabel(entry: AuditLog): string {
  const role = tOr(`role.${entry.actor_role}`, entry.actor_role);
  if (!entry.actor_id) {
    return t("audit.system");
  }
  return entry.actor_name ? t("audit.actor_value", { name: entry.actor_name, role }) : role;
}

function pretty(value: unknown): string {
  return value === null || value === undefined ? "—" : JSON.stringify(value, null, 2);
}

function DetailDialog({ entry, onClose }: { entry: AuditLog; onClose: () => void }) {
  return (
    <Dialog open title={actionLabel(entry.action)} onClose={onClose}>
      <div className="flex flex-col gap-4 text-[15px]">
        <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1.5">
          <dt className="text-muted">{t("audit.time")}</dt>
          <dd>{formatDateTime(entry.created_at)}</dd>
          <dt className="text-muted">{t("audit.actor")}</dt>
          <dd>{actorLabel(entry)}</dd>
          <dt className="text-muted">{t("audit.entity")}</dt>
          <dd className="break-all">
            {entityLabel(entry.entity)} · <span className="font-mono text-sm">{entry.entity_id}</span>
          </dd>
          {entry.reason && (
            <>
              <dt className="text-muted">{t("audit.reason")}</dt>
              <dd>{entry.reason}</dd>
            </>
          )}
          <dt className="text-muted">{t("audit.ip")}</dt>
          <dd className="font-mono text-sm">{entry.ip || "—"}</dd>
          <dt className="text-muted">{t("audit.device")}</dt>
          <dd className="text-sm break-words">{entry.user_agent || "—"}</dd>
        </dl>
        <div className="grid gap-3 md:grid-cols-2">
          <div className="flex flex-col gap-1.5">
            <p className="font-bold">{t("audit.before")}</p>
            <pre className="max-h-64 overflow-auto rounded-xl bg-subtle p-3 text-xs leading-relaxed">
              {pretty(entry.before)}
            </pre>
          </div>
          <div className="flex flex-col gap-1.5">
            <p className="font-bold">{t("audit.after")}</p>
            <pre className="max-h-64 overflow-auto rounded-xl bg-subtle p-3 text-xs leading-relaxed">
              {pretty(entry.after)}
            </pre>
          </div>
        </div>
      </div>
    </Dialog>
  );
}

export default function AuditPage() {
  const [draft, setDraft] = useState(emptyFilter);
  const [filter, setFilter] = useState(emptyFilter);
  const logs = useAuditLogs(filter);
  const [open, setOpen] = useState<AuditLog | null>(null);
  const items = logs.data?.pages.flatMap((page) => page.data) ?? [];

  const apply = (event: FormEvent) => {
    event.preventDefault();
    setFilter({
      entity: draft.entity,
      action: draft.action.trim(),
      from: draft.from ? fromDateTimeInput(`${draft.from}T00:00`) : "",
      to: draft.to ? fromDateTimeInput(`${draft.to}T23:59`) : "",
    });
  };

  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t("nav.audit")} description={t("audit.page_intro")} />
      <Card className="p-4">
        <form
          onSubmit={apply}
          className="grid gap-3 sm:grid-cols-2 lg:grid-cols-[200px_minmax(0,1fr)_170px_170px_auto] lg:items-end"
        >
          <SelectField
            label={t("audit.entity")}
            value={draft.entity}
            onChange={(event) => setDraft({ ...draft, entity: event.target.value })}
          >
            <option value="">{t("users.status_all")}</option>
            {ENTITIES.map((entity) => (
              <option key={entity} value={entity}>
                {entityLabel(entity)}
              </option>
            ))}
          </SelectField>
          <TextField
            label={t("audit.action_code")}
            placeholder={t("audit.action_hint")}
            value={draft.action}
            onChange={(event) => setDraft({ ...draft, action: event.target.value })}
          />
          <TextField
            type="date"
            label={t("audit.from")}
            value={draft.from}
            onChange={(event) => setDraft({ ...draft, from: event.target.value })}
          />
          <TextField
            type="date"
            label={t("audit.to")}
            value={draft.to}
            onChange={(event) => setDraft({ ...draft, to: event.target.value })}
          />
          <Button type="submit" icon="search" className="sm:col-span-2 lg:col-span-1">
            {t("question.apply")}
          </Button>
        </form>
      </Card>
      {logs.isPending ? (
        <Loading />
      ) : items.length === 0 ? (
        <EmptyState icon="list" title={t("audit.empty")} />
      ) : (
        <Card className="p-2">
          <ul className="flex flex-col divide-y divide-line">
            {items.map((entry) => (
              <li key={entry.id}>
                <button
                  type="button"
                  onClick={() => setOpen(entry)}
                  className="flex min-h-14 w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left hover:bg-subtle"
                >
                  <div className="min-w-0 flex-1">
                    <p className="truncate font-semibold">{actionLabel(entry.action)}</p>
                    <p className="truncate text-sm text-muted">
                      {formatDateTime(entry.created_at)} · {actorLabel(entry)}
                      {entry.reason ? ` · ${entry.reason}` : ""}
                    </p>
                  </div>
                  <span className="hidden sm:block">
                    <Badge tone="neutral">{entityLabel(entry.entity)}</Badge>
                  </span>
                </button>
              </li>
            ))}
          </ul>
          {logs.hasNextPage && (
            <div className="flex justify-center p-3">
              <Button onClick={() => void logs.fetchNextPage()} disabled={logs.isFetchingNextPage}>
                {t("ui.load_more")}
              </Button>
            </div>
          )}
        </Card>
      )}
      {open && <DetailDialog entry={open} onClose={() => setOpen(null)} />}
    </div>
  );
}
