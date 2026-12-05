import { type ReactNode, useEffect, useRef } from "react";
import { Link, NavLink } from "react-router";

import { cn } from "../lib/cn";
import { t } from "../lib/i18n";
import { Button } from "./button";
import { Icon, type IconName } from "./icon";

export interface Crumb {
  label: string;
  to?: string;
}

export function PageHeader({
  title,
  eyebrow,
  crumbs,
  meta,
  actions,
  description,
}: {
  title: string;
  description?: string;
  eyebrow?: ReactNode;
  crumbs?: Crumb[];
  meta?: ReactNode;
  actions?: ReactNode;
}) {
  return (
    <header className="flex flex-wrap items-end justify-between gap-4">
      <div className="flex min-w-0 flex-col gap-2">
        {crumbs && crumbs.length > 0 && (
          <nav aria-label={t("ui.breadcrumb")} className="text-sm font-semibold text-muted">
            <ol className="flex flex-wrap items-center gap-1.5">
              {crumbs.map((crumb, index) => (
                <li key={`${crumb.label}-${index}`} className="flex items-center gap-1.5">
                  {index > 0 && <Icon name="right" className="size-4" />}
                  {crumb.to ? (
                    <Link to={crumb.to} className="underline-offset-4 hover:underline">
                      {crumb.label}
                    </Link>
                  ) : (
                    <span aria-current="page">{crumb.label}</span>
                  )}
                </li>
              ))}
            </ol>
          </nav>
        )}
        {eyebrow && <div className="text-sm font-semibold text-muted">{eyebrow}</div>}
        <h1 className="text-2xl font-extrabold tracking-tight md:text-[32px]">{title}</h1>
        {description && <p className="max-w-2xl text-[15px] leading-relaxed text-muted">{description}</p>}
        {meta && <div className="flex flex-wrap gap-2 text-sm font-semibold text-soft">{meta}</div>}
      </div>
      {actions && (
        <div className="flex w-full flex-wrap gap-2.5 whitespace-nowrap sm:w-auto [&>*]:grow sm:[&>*]:grow-0">
          {actions}
        </div>
      )}
    </header>
  );
}

export function Chip({ icon, children }: { icon?: IconName; children: ReactNode }) {
  return (
    <span className="inline-flex items-center gap-1.5 rounded-full bg-brand-soft px-3 py-1.5 text-sm font-semibold text-soft">
      {icon && <Icon name={icon} className="size-4" />}
      {children}
    </span>
  );
}

export interface TabItem {
  to: string;
  label: string;
  icon?: IconName;
  end?: boolean;
}

export function TabNav({ items, label }: { items: TabItem[]; label: string }) {
  return (
    <nav aria-label={label} className="-mx-1 overflow-x-auto">
      <ul className="flex min-w-max gap-6 px-1">
        {items.map((item) => (
          <li key={item.to}>
            <NavLink
              to={item.to}
              end={item.end ?? false}
              className={({ isActive }) =>
                cn(
                  "inline-flex min-h-13 items-center gap-2 border-b-3 text-[15px] whitespace-nowrap",
                  isActive
                    ? "border-brand font-extrabold text-brand-text"
                    : "border-transparent font-semibold text-muted hover:text-ink",
                )
              }
            >
              {item.icon && <Icon name={item.icon} className="size-[18px]" />}
              {item.label}
            </NavLink>
          </li>
        ))}
      </ul>
    </nav>
  );
}

export function Dialog({
  open,
  title,
  onClose,
  children,
  footer,
}: {
  open: boolean;
  title: string;
  onClose: () => void;
  children: ReactNode;
  footer?: ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);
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
  return (
    <dialog
      ref={ref}
      onClose={onClose}
      aria-labelledby="dialog-title"
      className="m-auto w-[min(560px,calc(100vw-24px))] rounded-2xl border border-line bg-surface p-0 text-ink backdrop:bg-black/40"
    >
      <div className="flex items-center justify-between gap-3 border-b border-line px-5 py-4">
        <h2 id="dialog-title" className="text-lg font-extrabold">
          {title}
        </h2>
        <Button
          variant="ghost"
          size="sm"
          className="size-11 px-0"
          aria-label={t("ui.close")}
          onClick={onClose}
        >
          <Icon name="x" />
        </Button>
      </div>
      <div className="max-h-[70vh] overflow-y-auto px-5 py-4">{children}</div>
      {footer && (
        <div className="flex gap-2.5 border-t border-line px-5 py-4 [&>*]:min-w-0 [&>*]:flex-1">{footer}</div>
      )}
    </dialog>
  );
}

export function ConfirmDialog({
  open,
  title,
  message,
  confirmLabel,
  danger,
  pending,
  onConfirm,
  onClose,
}: {
  open: boolean;
  title: string;
  message: ReactNode;
  confirmLabel: string;
  danger?: boolean;
  pending?: boolean;
  onConfirm: () => void;
  onClose: () => void;
}) {
  return (
    <Dialog
      open={open}
      title={title}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t("ui.cancel")}</Button>
          <Button variant={danger ? "danger" : "primary"} onClick={onConfirm} disabled={pending}>
            {confirmLabel}
          </Button>
        </>
      }
    >
      <div className="text-[15px] leading-relaxed text-soft">{message}</div>
    </Dialog>
  );
}

export function Segmented<T extends string>({
  items,
  value,
  onChange,
  label,
}: {
  items: { id: T; label: string }[];
  value: T;
  onChange: (value: T) => void;
  label: string;
}) {
  return (
    <div role="tablist" aria-label={label} className="flex gap-2 overflow-x-auto pb-1">
      {items.map((item) => (
        <button
          key={item.id}
          type="button"
          role="tab"
          aria-selected={value === item.id}
          onClick={() => onChange(item.id)}
          className={cn(
            "min-h-11 shrink-0 rounded-full px-4 text-[15px] font-bold transition-colors",
            value === item.id
              ? "bg-brand text-brand-on"
              : "border border-line bg-surface text-soft hover:border-line-strong",
          )}
        >
          {item.label}
        </button>
      ))}
    </div>
  );
}
