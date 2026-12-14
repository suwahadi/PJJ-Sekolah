import type { HTMLAttributes, ReactNode } from "react";

import { cn } from "../lib/cn";
import { Icon, type IconName } from "./icon";

export function Card({ className, ...rest }: HTMLAttributes<HTMLElement>) {
  return <section className={cn("rounded-2xl border border-line bg-surface", className)} {...rest} />;
}

export function CardTitle({
  children,
  icon,
  action,
  className,
}: {
  children: ReactNode;
  icon?: IconName;
  action?: ReactNode;
  className?: string;
}) {
  return (
    <div className={cn("flex items-start justify-between gap-3", className)}>
      <h2 className="flex min-w-0 items-start gap-2 text-lg leading-snug font-extrabold">
        {icon && <Icon name={icon} className="mt-0.5 text-muted" />}
        <span className="min-w-0">{children}</span>
      </h2>
      {action && <div className="shrink-0 whitespace-nowrap">{action}</div>}
    </div>
  );
}

export type Tone = "ok" | "warn" | "danger" | "info" | "neutral" | "brand";

const tones: Record<Tone, string> = {
  ok: "bg-ok-bg text-ok",
  warn: "bg-warn-bg text-warn",
  danger: "bg-danger-bg text-danger",
  info: "bg-info-bg text-info",
  neutral: "bg-neutral-bg text-neutral",
  brand: "bg-brand-soft text-brand-text",
};

export function Badge({
  tone = "neutral",
  children,
  className,
}: {
  tone?: Tone;
  children: ReactNode;
  className?: string;
}) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-[13px] font-bold whitespace-nowrap",
        tones[tone],
        className,
      )}
    >
      {children}
    </span>
  );
}

const alertIcons: Record<Tone, IconName> = {
  ok: "check",
  warn: "alert",
  danger: "alert",
  info: "info",
  neutral: "info",
  brand: "info",
};

export function Alert({
  tone = "info",
  children,
  action,
  className,
}: {
  tone?: Tone;
  children: ReactNode;
  action?: ReactNode;
  className?: string;
}) {
  const live = tone === "danger" || tone === "warn";
  return (
    <div
      role={live ? "alert" : "status"}
      className={cn(
        "flex items-start gap-3 rounded-xl px-4 py-3 text-base leading-relaxed",
        tones[tone],
        className,
      )}
    >
      <Icon name={alertIcons[tone]} className="mt-0.5" />
      <div className="min-w-0 flex-1">{children}</div>
      {action}
    </div>
  );
}

export function Stat({
  label,
  value,
  hint,
  tone,
}: {
  label: string;
  value: ReactNode;
  hint?: ReactNode;
  tone?: "ok" | "danger" | undefined;
}) {
  return (
    <Card className="flex min-w-0 flex-col justify-between gap-1 px-3 py-3 sm:px-5 sm:py-4">
      <span className="text-sm leading-snug font-semibold text-muted [overflow-wrap:normal]">{label}</span>
      <span
        className={cn(
          "text-2xl font-extrabold tracking-tight sm:text-3xl",
          tone === "ok" ? "text-ok" : tone === "danger" ? "text-danger" : "text-brand-text",
        )}
      >
        {value}
      </span>
      {hint && <span className="text-sm text-soft">{hint}</span>}
    </Card>
  );
}

export function Avatar({ name, className }: { name: string; className?: string }) {
  const initials = name
    .split(/\s+/)
    .filter((part) => /^\p{L}/u.test(part))
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase())
    .join("");
  return (
    <span
      aria-hidden="true"
      className={cn(
        "grid size-10 shrink-0 place-items-center rounded-full bg-brand-soft font-extrabold text-brand-text",
        className,
      )}
    >
      {initials}
    </span>
  );
}
