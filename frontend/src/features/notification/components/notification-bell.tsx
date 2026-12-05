import { NavLink } from "react-router";

import { cn } from "../../../shared/lib/cn";
import { t } from "../../../shared/lib/i18n";
import { Icon } from "../../../shared/ui/icon";
import { useUnreadCount } from "../api/notifications";

function CountBadge({ count, className }: { count: number; className?: string }) {
  if (count <= 0) {
    return null;
  }
  return (
    <span
      className={cn(
        "grid min-w-5 place-items-center rounded-full bg-accent px-1.5 text-[11px] leading-5 font-extrabold text-[#12403c]",
        className,
      )}
    >
      {count > 99 ? "99+" : count}
    </span>
  );
}

export function NotificationBell({ variant }: { variant: "side" | "top" }) {
  const unread = useUnreadCount();
  const count = unread.data ?? 0;
  const label = count > 0 ? t("notification.label_unread", { count }) : t("nav.notifications");
  if (variant === "top") {
    return (
      <NavLink
        to="/notifications"
        aria-label={label}
        className="relative grid size-11 shrink-0 place-items-center rounded-xl bg-white/10 hover:bg-white/16"
      >
        <Icon name="bell" />
        <CountBadge count={count} className="absolute -top-1 -right-1" />
      </NavLink>
    );
  }
  return (
    <NavLink
      to="/notifications"
      aria-label={label}
      className={({ isActive }) =>
        cn(
          "flex min-h-11 items-center gap-3 rounded-xl px-3.5 text-[15px] font-semibold transition-colors",
          isActive ? "bg-white/14 opacity-100" : "opacity-80 hover:bg-white/8 hover:opacity-100",
        )
      }
    >
      {({ isActive }) => (
        <>
          <Icon name="bell" className={isActive ? "text-accent" : undefined} />
          <span className="flex-1">{t("nav.notifications")}</span>
          <CountBadge count={count} />
        </>
      )}
    </NavLink>
  );
}
