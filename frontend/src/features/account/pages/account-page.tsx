import { useState } from "react";
import { Link } from "react-router";

import { accountItem, navigationFor } from "../../../app/shell/navigation";
import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { QueryView } from "../../../shared/ui/feedback";
import { Icon } from "../../../shared/ui/icon";
import { ConfirmDialog, PageHeader } from "../../../shared/ui/layout";
import { Alert, Avatar, Badge, Card, CardTitle } from "../../../shared/ui/surface";
import { useMe } from "../../auth/api/auth";
import { LogoutDialog } from "../../auth/components/logout-dialog";
import { ChangePasswordForm } from "../../auth/pages/change-password-page";
import { NotificationSettings } from "../../notification/components/notification-settings";
import { useEndSession, useSessions } from "../api/sessions";

function Identity() {
  const me = useMe();
  const user = me.data?.user;
  if (!user) {
    return null;
  }
  const number = user.nisn ?? user.nip ?? user.username;
  return (
    <Card className="flex items-center gap-4 p-5">
      <Avatar name={user.full_name} className="size-14 text-lg" />
      <div className="min-w-0">
        <p className="truncate text-lg font-extrabold text-ink">{user.full_name}</p>
        <p className="text-[15px] text-muted">
          {t(`role.${user.role}`)}
          {number ? ` · ${number}` : ""}
        </p>
      </div>
    </Card>
  );
}

function MoreMenu() {
  const me = useMe();
  const user = me.data?.user;
  if (!user) {
    return null;
  }
  const hidden = navigationFor(user).filter((item) => !item.mobile);
  if (hidden.length === 0) {
    return null;
  }
  return (
    <Card className="p-2 lg:hidden">
      <nav aria-label={t("nav.more")}>
        <ul className="flex flex-col">
          {hidden.map((item) => (
            <li key={item.to}>
              <Link
                to={item.to}
                className="flex min-h-12 items-center gap-3 rounded-xl px-3 font-semibold hover:bg-subtle"
              >
                <Icon name={item.icon} className="text-muted" />
                <span className="flex-1">{t(item.label)}</span>
                <Icon name="right" className="text-muted" />
              </Link>
            </li>
          ))}
        </ul>
      </nav>
    </Card>
  );
}

function Sessions() {
  const sessions = useSessions();
  const end = useEndSession();
  const [target, setTarget] = useState<string | null>(null);
  return (
    <Card className="flex flex-col gap-4 p-5">
      <CardTitle icon="shield">{t("account.sessions_title")}</CardTitle>
      <QueryView query={sessions}>
        {(items) => (
          <ul className="flex flex-col divide-y divide-line">
            {items.map((session) => (
              <li key={session.id} className="flex items-center gap-3 py-3">
                <div className="min-w-0 flex-1">
                  <p className="truncate font-semibold">
                    {session.device_label || t("account.unknown_device")}
                  </p>
                  <p className="truncate text-sm text-muted">
                    {t("account.last_seen", { time: formatDateTime(session.last_seen_at) })}
                  </p>
                </div>
                {session.current ? (
                  <Badge tone="ok">{t("account.this_device")}</Badge>
                ) : (
                  <Button size="sm" onClick={() => setTarget(session.id)}>
                    {t("account.end_session")}
                  </Button>
                )}
              </li>
            ))}
          </ul>
        )}
      </QueryView>
      <ConfirmDialog
        open={target !== null}
        title={t("account.end_session_title")}
        message={t("account.end_session_body")}
        confirmLabel={t("account.end_session")}
        danger
        pending={end.isPending}
        error={end.error}
        onConfirm={() => target && end.mutate(target, { onSuccess: () => setTarget(null) })}
        onClose={() => setTarget(null)}
      />
    </Card>
  );
}

export default function AccountPage() {
  const [loggingOut, setLoggingOut] = useState(false);
  const [changed, setChanged] = useState(false);
  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t(accountItem.label)} />
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
        <div className="flex flex-col gap-6">
          <Identity />
          <MoreMenu />
          <Card className="flex flex-col gap-4 p-5">
            <CardTitle icon="lock">{t("auth.change_password_title")}</CardTitle>
            {changed && <Alert tone="ok">{t("account.password_changed")}</Alert>}
            <ChangePasswordForm onDone={() => setChanged(true)} />
          </Card>
        </div>
        <div className="flex flex-col gap-6">
          <NotificationSettings />
          <Sessions />
          <Button icon="logout" onClick={() => setLoggingOut(true)} className="w-full lg:hidden">
            {t("auth.logout")}
          </Button>
          <LogoutDialog open={loggingOut} onClose={() => setLoggingOut(false)} />
        </div>
      </div>
    </div>
  );
}
