import type { ReactNode } from "react";

import { errorMessage } from "../lib/errors";
import { t } from "../lib/i18n";
import { Button } from "./button";
import { Icon, type IconName } from "./icon";
import { Alert } from "./surface";

export function Loading({ label = t("app.loading") }: { label?: string }) {
  return (
    <div role="status" className="flex items-center gap-3 py-8 text-muted">
      <span
        className="size-5 animate-spin rounded-full border-2 border-line-strong border-t-brand"
        aria-hidden="true"
      />
      <span>{label}</span>
    </div>
  );
}

export function ListSkeleton({ rows, rowClassName }: { rows: number; rowClassName: string }) {
  return (
    <div role="status" className="flex flex-col gap-3">
      <span className="sr-only">{t("app.loading")}</span>
      {Array.from({ length: rows }, (_, index) => (
        <div
          key={index}
          aria-hidden="true"
          className={`animate-pulse rounded-xl bg-subtle ${rowClassName}`}
        />
      ))}
    </div>
  );
}

export function ErrorState({ error, onRetry }: { error: unknown; onRetry?: () => void }) {
  return (
    <Alert
      tone="danger"
      action={
        onRetry && (
          <Button size="sm" onClick={onRetry} icon="refresh">
            {t("app.retry")}
          </Button>
        )
      }
    >
      {errorMessage(error)}
    </Alert>
  );
}

export function EmptyState({
  icon = "info",
  title,
  children,
  action,
}: {
  icon?: IconName;
  title: string;
  children?: ReactNode;
  action?: ReactNode;
}) {
  return (
    <div className="flex flex-col items-center gap-3 rounded-2xl border border-dashed border-line-strong px-6 py-10 text-center">
      <span className="grid size-12 place-items-center rounded-2xl bg-brand-soft text-brand-text">
        <Icon name={icon} className="size-6" />
      </span>
      <p className="text-lg font-bold text-ink">{title}</p>
      {children && <div className="max-w-md text-[15px] text-muted">{children}</div>}
      {action}
    </div>
  );
}

interface QueryLike<T> {
  data: T | undefined;
  isPending: boolean;
  isError: boolean;
  error: unknown;
  refetch: () => unknown;
}

export function QueryView<T>({
  query,
  children,
  loading,
}: {
  query: QueryLike<T>;
  children: (data: T) => ReactNode;
  loading?: ReactNode;
}) {
  if (query.isPending) {
    return loading ?? <Loading />;
  }
  if (query.isError || query.data === undefined) {
    return <ErrorState error={query.error} onRetry={() => void query.refetch()} />;
  }
  return children(query.data);
}
