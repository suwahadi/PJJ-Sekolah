import { useState } from "react";

import type { Backup, SystemStatus } from "../../../shared/api/types";
import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { formatBytes, formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button, buttonClass } from "../../../shared/ui/button";
import { EmptyState, ErrorState, Loading, QueryView } from "../../../shared/ui/feedback";
import { TextField } from "../../../shared/ui/field";
import { Icon } from "../../../shared/ui/icon";
import { Dialog, PageHeader } from "../../../shared/ui/layout";
import { Alert, Badge, Card, CardTitle, type Tone } from "../../../shared/ui/surface";
import {
  backupDownloadUrl,
  isBackupActive,
  useBackups,
  useRestoreBackup,
  useRunBackup,
  useSystemStatus,
} from "../api/backups";

const statusTone: Record<Backup["status"], Tone> = {
  pending: "info",
  running: "info",
  succeeded: "ok",
  failed: "danger",
};

function StatusRow({ label, value, tone }: { label: string; value: string; tone?: Tone }) {
  return (
    <div className="flex items-center justify-between gap-3 py-2.5">
      <dt className="text-muted">{label}</dt>
      <dd className="text-right font-semibold">{tone ? <Badge tone={tone}>{value}</Badge> : value}</dd>
    </div>
  );
}

function SystemCard({ status }: { status: SystemStatus }) {
  return (
    <Card className="flex flex-col gap-2 p-5">
      <CardTitle icon="settings">{t("system.status_title")}</CardTitle>
      {status.maintenance_mode && <Alert tone="warn">{t("system.maintenance_on")}</Alert>}
      {!status.backup_directory_ready && <Alert tone="danger">{t("system.backup_dir_missing")}</Alert>}
      {status.certificate_expiring && <Alert tone="danger">{t("system.certificate_expiring")}</Alert>}
      {status.storage && status.storage.pending_objects > 0 && (
        <Alert tone="info">{t("system.storage_moving", { count: status.storage.pending_objects })}</Alert>
      )}
      <dl className="flex flex-col divide-y divide-line text-base">
        <StatusRow label={t("system.version")} value={status.version} />
        <StatusRow
          label={t("system.schema")}
          value={t("system.schema_value", {
            current: status.schema_version,
            latest: status.latest_migration,
          })}
          {...(status.schema_version < status.latest_migration ? { tone: "warn" as const } : {})}
        />
        <StatusRow label={t("system.database_size")} value={formatBytes(status.database_bytes)} />
        {status.disk && (
          <StatusRow
            label={t("system.disk_free")}
            value={t("system.disk_value", {
              free: formatBytes(status.disk.free_bytes),
              total: formatBytes(status.disk.total_bytes),
            })}
          />
        )}
        {status.storage && (
          <StatusRow label={t("system.storage")} value={t(`system.storage_${status.storage.backend}`)} />
        )}
        <StatusRow
          label={t("system.certificate")}
          value={
            status.certificate_expires_at
              ? formatDateTime(status.certificate_expires_at)
              : t("system.certificate_unknown")
          }
          {...(status.certificate_expiring ? { tone: "danger" as const } : {})}
        />
        <StatusRow
          label={t("system.backup_schedule")}
          value={status.backup_enabled ? t("system.backup_on") : t("system.backup_off")}
          tone={status.backup_enabled ? "ok" : "warn"}
        />
        <StatusRow
          label={t("system.last_success")}
          value={
            status.last_successful_backup?.finished_at
              ? formatDateTime(status.last_successful_backup.finished_at)
              : t("system.never")
          }
        />
        <StatusRow
          label={t("system.last_download")}
          value={status.last_download_at ? formatDateTime(status.last_download_at) : t("system.never")}
        />
      </dl>
    </Card>
  );
}

function RestoreDialog({ backup, onClose }: { backup: Backup; onClose: () => void }) {
  const restore = useRestoreBackup();
  const [password, setPassword] = useState("");
  return (
    <Dialog
      open
      title={t("backup.restore_title")}
      onClose={onClose}
      footer={
        restore.isSuccess ? (
          <Button variant="primary" onClick={onClose}>
            {t("ui.close")}
          </Button>
        ) : (
          <>
            <Button onClick={onClose}>{t("ui.cancel")}</Button>
            <Button
              variant="danger"
              disabled={password === "" || restore.isPending}
              onClick={() => restore.mutate({ id: backup.id, password })}
            >
              {t("backup.restore_confirm")}
            </Button>
          </>
        )
      }
    >
      {restore.isSuccess ? (
        <Alert tone="info">{t("backup.restore_queued")}</Alert>
      ) : (
        <div className="flex flex-col gap-4">
          <Alert tone="danger">
            {t("backup.restore_warning", { date: formatDateTime(backup.finished_at ?? backup.created_at) })}
          </Alert>
          <TextField
            type="password"
            autoComplete="current-password"
            label={t("backup.restore_password")}
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            error={fieldError(restore.error, "password")}
          />
          {restore.isError && !fieldError(restore.error, "password") && (
            <Alert tone="danger">{errorMessage(restore.error)}</Alert>
          )}
        </div>
      )}
    </Dialog>
  );
}

function BackupRow({ backup, onRestore }: { backup: Backup; onRestore: () => void }) {
  const ready = backup.status === "succeeded" && backup.file_name !== null;
  return (
    <li className="flex flex-col gap-2 px-4 py-3 sm:flex-row sm:items-center">
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-2">
          <p className="font-semibold">{formatDateTime(backup.created_at)}</p>
          <Badge tone={statusTone[backup.status]}>{t(`backup.status_${backup.status}`)}</Badge>
          <Badge tone="neutral">{t(`backup.kind_${backup.kind}`)}</Badge>
          {backup.restore_status && (
            <Badge tone={statusTone[backup.restore_status]}>
              {t(`backup.restore_status_${backup.restore_status}`)}
            </Badge>
          )}
        </div>
        <p className="text-sm text-muted">
          {[
            backup.size_bytes !== null ? formatBytes(backup.size_bytes) : null,
            backup.include_files ? t("backup.with_files") : t("backup.database_only"),
            backup.downloaded_at
              ? t("backup.downloaded", { time: formatDateTime(backup.downloaded_at) })
              : null,
          ]
            .filter(Boolean)
            .join(" · ")}
        </p>
        {(backup.error ?? backup.restore_error) && (
          <p className="text-sm font-semibold text-danger">{backup.error ?? backup.restore_error}</p>
        )}
      </div>
      {ready && (
        <div className="grid grid-cols-2 gap-2 sm:flex">
          <a href={backupDownloadUrl(backup.id)} className={buttonClass("secondary", "sm")} download>
            <Icon name="download" />
            {t("backup.download")}
          </a>
          <Button size="sm" variant="ghost" icon="refresh" onClick={onRestore}>
            {t("backup.restore")}
          </Button>
        </div>
      )}
    </li>
  );
}

export default function SystemPage() {
  const status = useSystemStatus();
  const backups = useBackups();
  const run = useRunBackup();
  const [restoring, setRestoring] = useState<Backup | null>(null);
  const items = backups.data?.pages.flatMap((page) => page.data) ?? [];
  const busy = items.some(isBackupActive);
  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t("nav.system")}
        description={t("system.page_intro")}
        actions={
          <Button
            variant="primary"
            icon="database"
            disabled={busy || run.isPending}
            onClick={() => run.mutate()}
          >
            {busy ? t("backup.running") : t("backup.run_now")}
          </Button>
        }
      />
      {run.isError && <Alert tone="danger">{errorMessage(run.error)}</Alert>}
      <div className="grid items-start gap-6 lg:grid-cols-[360px_minmax(0,1fr)]">
        <QueryView query={status}>{(data) => <SystemCard status={data} />}</QueryView>
        <Card className="overflow-hidden">
          <div className="border-b border-line px-4 py-3">
            <CardTitle icon="database">{t("backup.list_title")}</CardTitle>
          </div>
          {backups.isPending ? (
            <Loading />
          ) : backups.isError ? (
            <div className="p-4">
              <ErrorState error={backups.error} onRetry={() => void backups.refetch()} />
            </div>
          ) : items.length === 0 ? (
            <EmptyState icon="database" title={t("backup.empty")} />
          ) : (
            <ul className="flex flex-col divide-y divide-line">
              {items.map((backup) => (
                <BackupRow key={backup.id} backup={backup} onRestore={() => setRestoring(backup)} />
              ))}
            </ul>
          )}
          {backups.hasNextPage && (
            <div className="flex justify-center p-3">
              <Button onClick={() => void backups.fetchNextPage()} disabled={backups.isFetchingNextPage}>
                {t("ui.load_more")}
              </Button>
            </div>
          )}
        </Card>
      </div>
      {restoring && <RestoreDialog backup={restoring} onClose={() => setRestoring(null)} />}
    </div>
  );
}
