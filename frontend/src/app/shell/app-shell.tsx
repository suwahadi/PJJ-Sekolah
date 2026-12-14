import { useQuery } from "@tanstack/react-query";
import { type ReactNode, Suspense, useCallback, useEffect, useRef, useState } from "react";
import { NavLink, Outlet, useLocation } from "react-router";

import { useMe } from "../../features/auth/api/auth";
import { LogoutDialog } from "../../features/auth/components/logout-dialog";
import { api } from "../../shared/api/client";
import type { Semester } from "../../shared/api/types";
import { usePublicSettings } from "../../shared/hooks/use-branding";
import { useOnline } from "../../shared/hooks/use-online";
import { cn } from "../../shared/lib/cn";
import { t } from "../../shared/lib/i18n";
import { Loading } from "../../shared/ui/feedback";
import { Icon } from "../../shared/ui/icon";
import { Avatar } from "../../shared/ui/surface";
import { NotificationBell } from "../../features/notification/components/notification-bell";
import { accountItem, type NavItem, navigationFor } from "./navigation";

function useActiveSemester() {
  return useQuery({
    queryKey: ["semesters", "active"],
    queryFn: () => api.get<Semester>("/semesters/active"),
    staleTime: 30 * 60_000,
    retry: false,
  });
}

function SchoolMark({ compact }: { compact?: boolean }) {
  const settings = usePublicSettings();
  const semester = useActiveSemester();
  const name = settings.data?.["school.name"] || settings.data?.["branding.app_name"] || t("app.name");
  const hasLogo = Boolean(settings.data?.["branding.logo"]);
  return (
    <div className="flex min-w-0 items-center gap-3">
      <span
        className={cn(
          "grid shrink-0 place-items-center overflow-hidden rounded-xl bg-accent text-[#12403c]",
          compact ? "size-9" : "size-12",
        )}
      >
        {hasLogo ? (
          <img src="/api/v1/branding/icons/192.png" alt="" className="size-full object-cover" />
        ) : (
          <Icon name="school" className={compact ? "size-5" : "size-6"} />
        )}
      </span>
      <span className="min-w-0">
        <span
          className={cn("block truncate font-extrabold", compact ? "text-[15px]" : "text-base leading-tight")}
        >
          {name}
        </span>
        {!compact && semester.data && (
          <span className="mt-0.5 block text-[13px] opacity-75">
            {t("app.semester_label", {
              year: semester.data.academic_year_name,
              term: t(semester.data.term === 1 ? "app.term_odd" : "app.term_even"),
            })}
          </span>
        )}
      </span>
    </div>
  );
}

function SideLink({ item }: { item: NavItem }) {
  return (
    <NavLink
      to={item.to}
      end={item.end ?? false}
      className={({ isActive }) =>
        cn(
          "flex min-h-11 items-center gap-3 rounded-xl px-3.5 text-[15px] font-semibold transition-colors",
          isActive ? "bg-white/14 opacity-100" : "opacity-80 hover:bg-white/8 hover:opacity-100",
        )
      }
    >
      {({ isActive }) => (
        <>
          <Icon name={item.icon} className={isActive ? "text-accent" : undefined} />
          {t(item.label)}
        </>
      )}
    </NavLink>
  );
}

function BottomLink({ item }: { item: NavItem }) {
  return (
    <NavLink
      to={item.to}
      end={item.end ?? false}
      className={({ isActive }) =>
        cn(
          "flex min-h-14 flex-1 flex-col items-center justify-center gap-1 text-xs",
          isActive ? "font-extrabold text-brand-text" : "font-semibold text-muted",
        )
      }
    >
      {({ isActive }) => (
        <>
          <Icon name={item.icon} strokeWidth={isActive ? 2.4 : 2} className="size-[22px]" />
          {t(item.short ?? item.label)}
        </>
      )}
    </NavLink>
  );
}

function SidebarContent({
  user,
  items,
  onLogout,
}: {
  user: { full_name: string; role: "admin" | "teacher" | "student" };
  items: NavItem[];
  onLogout: () => void;
}) {
  return (
    <>
      <nav aria-label={t("nav.main")} className="flex flex-col gap-1">
        {items.map((item) => (
          <SideLink key={item.to} item={item} />
        ))}
        <NotificationBell variant="side" />
      </nav>
      <div className="mt-auto flex flex-col gap-3 border-t border-white/15 pt-5">
        <NavLink to={accountItem.to} className="flex items-center gap-3 rounded-xl p-1 hover:bg-white/8">
          <Avatar name={user.full_name} className="bg-white/90 text-[#12403c]" />
          <span className="min-w-0">
            <span className="block truncate text-[15px] font-bold">{user.full_name}</span>
            <span className="block text-[13px] opacity-75">{t(`role.${user.role}`)}</span>
          </span>
        </NavLink>
        <button
          type="button"
          onClick={onLogout}
          className="flex min-h-11 cursor-pointer items-center justify-center gap-2 rounded-xl border border-white/30 font-bold hover:bg-white/8"
        >
          <Icon name="logout" />
          {t("auth.logout")}
        </button>
      </div>
    </>
  );
}

function MenuDrawer({
  open,
  onClose,
  children,
}: {
  open: boolean;
  onClose: () => void;
  children: ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const { pathname } = useLocation();
  const last = useRef(pathname);
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) {
      return;
    }
    if (open && !dialog.open) {
      dialog.showModal();
    } else if (!open && dialog.open) {
      dialog.close();
    }
  }, [open]);
  useEffect(() => {
    if (last.current !== pathname) {
      last.current = pathname;
      onClose();
    }
  }, [pathname, onClose]);
  return (
    <dialog
      ref={ref}
      aria-label={t("nav.main")}
      onClose={onClose}
      onClick={(event) => {
        if (event.target === event.currentTarget) {
          onClose();
        }
      }}
      className="fixed inset-y-0 left-0 m-0 h-dvh max-h-none w-[min(300px,86vw)] max-w-none -translate-x-full flex-col gap-6 overflow-y-auto bg-brand p-0 px-4 pt-[max(20px,env(safe-area-inset-top))] pb-[max(20px,env(safe-area-inset-bottom))] text-brand-on transition-[translate,display,overlay] transition-discrete duration-200 backdrop:bg-black/45 backdrop:opacity-0 backdrop:transition-[opacity,display,overlay] backdrop:transition-discrete backdrop:duration-200 open:flex open:translate-x-0 open:backdrop:opacity-100 starting:open:-translate-x-full starting:open:backdrop:opacity-0 lg:hidden"
    >
      <div className="flex items-center justify-between gap-3 px-1">
        <SchoolMark />
        <button
          type="button"
          onClick={onClose}
          aria-label={t("nav.close_menu")}
          className="grid size-11 shrink-0 cursor-pointer place-items-center rounded-xl bg-white/10 hover:bg-white/16"
        >
          <Icon name="x" />
        </button>
      </div>
      {children}
    </dialog>
  );
}

export function AppShell() {
  const me = useMe();
  const [loggingOut, setLoggingOut] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const closeMenu = useCallback(() => setMenuOpen(false), []);
  const online = useOnline();
  const user = me.data?.user;
  if (!user) {
    return null;
  }
  const items = navigationFor(user);
  const mobileItems = [...items.filter((item) => item.mobile).slice(0, 4), accountItem];
  const logout = () => {
    setMenuOpen(false);
    setLoggingOut(true);
  };
  return (
    <div className="min-h-dvh lg:flex">
      <a
        href="#main"
        className="sr-only z-50 rounded-xl bg-accent px-4 py-3 font-bold text-[#12403c] focus:not-sr-only focus:fixed focus:top-3 focus:left-3"
      >
        {t("ui.skip_to_content")}
      </a>
      <aside className="sticky top-0 hidden h-dvh w-68 shrink-0 flex-col gap-7 overflow-y-auto bg-brand px-4 py-7 text-brand-on lg:flex">
        <div className="px-1">
          <SchoolMark />
        </div>
        <SidebarContent user={user} items={items} onLogout={logout} />
      </aside>
      <MenuDrawer open={menuOpen} onClose={closeMenu}>
        <SidebarContent user={user} items={items} onLogout={logout} />
      </MenuDrawer>
      <LogoutDialog open={loggingOut} onClose={() => setLoggingOut(false)} />
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-30 flex items-center gap-3 bg-brand px-4 pt-[max(12px,env(safe-area-inset-top))] pb-3 text-brand-on lg:hidden">
          <button
            type="button"
            onClick={() => setMenuOpen(true)}
            aria-label={t("nav.open_menu")}
            aria-expanded={menuOpen}
            aria-haspopup="dialog"
            className="grid size-11 shrink-0 cursor-pointer place-items-center rounded-xl bg-white/10 hover:bg-white/16"
          >
            <Icon name="menu" />
          </button>
          <div className="min-w-0 flex-1">
            <SchoolMark compact />
          </div>
          <NotificationBell variant="top" />
        </header>
        {!online && (
          <div
            role="status"
            className="flex items-center gap-2 bg-warn-bg px-4 py-2.5 text-sm font-semibold text-warn"
          >
            <Icon name="offline" className="size-4" />
            {t("app.offline")}
          </div>
        )}
        <main
          id="main"
          className="mx-auto w-full max-w-[1320px] flex-1 px-4 pt-5 pb-28 md:px-8 lg:px-10 lg:py-8"
        >
          <Suspense fallback={<Loading />}>
            <Outlet />
          </Suspense>
        </main>
        <nav
          aria-label={t("nav.main")}
          className="fixed inset-x-0 bottom-0 z-30 flex border-t border-line bg-surface pt-1 pr-[max(6px,env(safe-area-inset-right))] pb-[max(8px,env(safe-area-inset-bottom))] pl-[max(6px,env(safe-area-inset-left))] lg:hidden"
        >
          {mobileItems.map((item) => (
            <BottomLink key={item.to} item={item} />
          ))}
        </nav>
      </div>
    </div>
  );
}
