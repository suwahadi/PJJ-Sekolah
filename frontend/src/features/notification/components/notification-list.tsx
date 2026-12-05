import { useState } from "react";
import { useNavigate } from "react-router";

import type { AppNotification } from "../../../shared/api/types";
import { cn } from "../../../shared/lib/cn";
import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Icon, type IconName } from "../../../shared/ui/icon";
import { Alert } from "../../../shared/ui/surface";
import { useMarkRead } from "../api/notifications";
import { notificationTarget } from "../lib/target";

const icons: Record<AppNotification["type"], IconName> = {
  material_published: "book",
  assignment_published: "clipboard",
  assignment_due: "clock",
  grade_released: "award",
  announcement: "megaphone",
  attendance_opened: "attendance",
  backup_failed: "alert",
  backup_reminder: "database",
};

export function NotificationList({ items }: { items: AppNotification[] }) {
  const navigate = useNavigate();
  const markRead = useMarkRead();
  const [failed, setFailed] = useState(false);
  const open = async (item: AppNotification) => {
    setFailed(false);
    if (!item.read_at) {
      markRead.mutate({ ids: [item.id] });
    }
    try {
      void navigate(await notificationTarget(item));
    } catch {
      setFailed(true);
    }
  };
  return (
    <div className="flex flex-col gap-3">
      {failed && <Alert tone="warn">{t("notification.target_missing")}</Alert>}
      <ul className="flex flex-col gap-2">
        {items.map((item) => (
          <li key={item.id}>
            <button
              type="button"
              onClick={() => void open(item)}
              className={cn(
                "flex w-full items-start gap-3 rounded-2xl border px-4 py-3.5 text-left transition-colors hover:border-line-strong",
                item.read_at ? "border-line bg-surface" : "border-brand/30 bg-brand-soft",
              )}
            >
              <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-white text-brand-text">
                <Icon name={icons[item.type]} />
              </span>
              <span className="min-w-0 flex-1">
                <span className="flex items-center gap-2">
                  {!item.read_at && (
                    <span className="size-2 shrink-0 rounded-full bg-accent-strong" aria-hidden="true" />
                  )}
                  <span className="font-bold text-ink">{item.title}</span>
                </span>
                <span className="mt-0.5 block text-[15px] text-soft">{item.body}</span>
                <span className="mt-1 block text-sm text-muted">{formatDateTime(item.created_at)}</span>
              </span>
              {!item.read_at && <span className="sr-only">{t("notification.unread")}</span>}
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}
