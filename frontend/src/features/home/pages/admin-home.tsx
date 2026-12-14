import { Link } from "react-router";

import type { ReportDashboard, SettingGroup, SystemStatus } from "../../../shared/api/types";
import { formatDateTime, formatNumber } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { serverNow } from "../../../shared/lib/server-clock";
import { Loading, QueryView } from "../../../shared/ui/feedback";
import { Alert, Card, CardTitle, Stat } from "../../../shared/ui/surface";
import { useSystemStatus } from "../../backup/api/backups";
import { useReportDashboard } from "../../report/api/reports";
import { useSettingGroups } from "../../setting/api/settings";
import { Greeting } from "../components/greeting";
import { QuickActions } from "../components/quick-actions";
import { LatestAnnouncementsCard } from "../components/latest-card";

const DAY_MS = 86_400_000;

function overallRate(dashboard: ReportDashboard): number | null {
  const present = dashboard.attendance.reduce((sum, row) => sum + row.present, 0);
  const expected = dashboard.attendance.reduce((sum, row) => sum + row.expected, 0);
  return expected > 0 ? (present / expected) * 100 : null;
}

function AttendanceCard({ dashboard }: { dashboard: ReportDashboard }) {
  const rows = [...dashboard.attendance].sort((a, b) => a.class_name.localeCompare(b.class_name, "id"));
  return (
    <Card className="flex flex-col gap-3 p-5">
      <CardTitle
        icon="attendance"
        action={
          <Link to="/admin/reports" className="text-base font-bold text-brand-text hover:underline">
            {t("ui.see_all")}
          </Link>
        }
      >
        {t("admin_home.attendance_today")}
      </CardTitle>
      {rows.length === 0 ? (
        <p className="text-base text-muted">{t("admin_home.no_classes")}</p>
      ) : (
        <ul className="flex flex-col gap-2.5">
          {rows.map((row) => {
            const rate = row.rate ?? 0;
            return (
              <li key={row.class_id} className="flex items-center gap-3">
                <span className="w-16 shrink-0 font-bold">{row.class_name}</span>
                <div className="h-2.5 min-w-0 flex-1 overflow-hidden rounded-full bg-subtle">
                  <div
                    className="h-full rounded-full bg-brand"
                    style={{ width: `${Math.min(rate, 100)}%` }}
                  />
                </div>
                <span className="w-24 shrink-0 text-right text-sm tabular-nums text-muted">
                  {row.sessions === 0
                    ? t("admin_home.no_session")
                    : `${row.present}/${row.expected} · ${formatNumber(rate, 0)}%`}
                </span>
              </li>
            );
          })}
        </ul>
      )}
    </Card>
  );
}

function MissingMaterialCard({ dashboard }: { dashboard: ReportDashboard }) {
  return (
    <Card className="flex flex-col gap-3 p-5">
      <CardTitle icon="book">{t("admin_home.missing_material")}</CardTitle>
      {dashboard.missing_material.length === 0 ? (
        <p className="text-base text-muted">{t("admin_home.missing_none")}</p>
      ) : (
        <ul className="flex flex-col divide-y divide-line">
          {dashboard.missing_material.map((room) => (
            <li key={room.classroom_id}>
              <Link to={`/classrooms/${room.classroom_id}`} className="flex flex-col py-2.5 hover:underline">
                <span className="font-semibold">
                  {room.subject_name} · {room.class_name}
                </span>
                <span className="text-sm text-muted">{room.teacher_name}</span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </Card>
  );
}

function reminderDays(groups: SettingGroup[] | undefined): number | null {
  const item = groups
    ?.find((group) => group.group === "backup")
    ?.items.find((entry) => entry.key === "backup.download_reminder_days");
  return typeof item?.value === "number" ? item.value : null;
}

function SystemAlerts({ status, groups }: { status: SystemStatus; groups: SettingGroup[] | undefined }) {
  const days = reminderDays(groups);
  const alerts: string[] = [];
  if (status.maintenance_mode) {
    alerts.push(t("system.maintenance_on"));
  }
  if (!status.backup_directory_ready) {
    alerts.push(t("system.backup_dir_missing"));
  }
  if (status.last_backup?.status === "failed") {
    alerts.push(t("admin_home.backup_failed"));
  }
  const lastDownload = status.last_download_at ? Date.parse(status.last_download_at) : 0;
  if (status.last_successful_backup && days !== null && serverNow() - lastDownload > days * DAY_MS) {
    alerts.push(t("admin_home.backup_not_downloaded", { days }));
  }
  if (status.certificate_expiring && status.certificate_expires_at) {
    alerts.push(
      t("admin_home.certificate_expiring", { date: formatDateTime(status.certificate_expires_at) }),
    );
  }
  if (alerts.length === 0) {
    return null;
  }
  return (
    <div className="flex flex-col gap-2">
      {alerts.map((message) => (
        <Alert key={message} tone="warn">
          <Link to="/admin/system" className="hover:underline">
            {message}
          </Link>
        </Alert>
      ))}
    </div>
  );
}

export default function AdminHome() {
  const dashboard = useReportDashboard();
  const status = useSystemStatus();
  const settings = useSettingGroups();
  if (status.isPending || settings.isPending) {
    return (
      <div className="flex flex-col gap-6">
        <Greeting />
        <Loading />
      </div>
    );
  }
  return (
    <div className="flex flex-col gap-6">
      <Greeting />
      {status.data && <SystemAlerts status={status.data} groups={settings.data} />}
      <QuickActions
        links={[
          { to: "/admin/users", icon: "users", label: t("nav.users") },
          { to: "/admin/teaching", icon: "book", label: t("nav.teaching"), short: t("nav.teaching_short") },
        ]}
        primary={{ to: "/announcements/new", icon: "megaphone", label: t("announcement.create_title") }}
      />
      <QueryView query={dashboard}>
        {(data) => {
          const rate = overallRate(data);
          return (
            <div className="flex flex-col gap-6">
              <div className="grid grid-cols-3 gap-2 sm:gap-3">
                <Stat
                  label={t("admin_home.stat_attendance")}
                  value={rate === null ? t("grade.none") : `${formatNumber(rate, 0)}%`}
                />
                <Stat label={t("admin_home.stat_quizzes")} value={data.active_quizzes} />
                <Stat label={t("admin_home.stat_attempts")} value={data.running_attempts} />
              </div>
              <div className="grid items-start gap-6 lg:grid-cols-2">
                <div className="flex min-w-0 flex-col gap-6">
                  <AttendanceCard dashboard={data} />
                  <LatestAnnouncementsCard />
                </div>
                <div className="flex min-w-0 flex-col gap-6">
                  <MissingMaterialCard dashboard={data} />
                </div>
              </div>
            </div>
          );
        }}
      </QueryView>
    </div>
  );
}
