import { type FormEvent, type ReactNode, useState } from "react";

import { cn } from "../lib/cn";
import { t } from "../lib/i18n";
import { Button } from "./button";
import { Card } from "./surface";

export function FilterBar({
  onSubmit,
  search,
  children,
  active = 0,
}: {
  onSubmit: () => void;
  search: ReactNode;
  children?: ReactNode;
  active?: number;
}) {
  const [open, setOpen] = useState(false);
  const submit = (event: FormEvent) => {
    event.preventDefault();
    onSubmit();
  };
  return (
    <Card className="p-3 md:p-4">
      <form onSubmit={submit} className="flex flex-wrap items-end gap-2.5">
        <div className="min-w-0 flex-1 xl:min-w-48">{search}</div>
        {children && (
          <Button
            icon="filter"
            className="relative size-12 shrink-0 px-0 xl:hidden"
            aria-expanded={open}
            aria-label={active > 0 ? t("ui.filter_count", { count: active }) : t("ui.filter")}
            onClick={() => setOpen(!open)}
          >
            {active > 0 && (
              <span className="absolute -top-1.5 -right-1.5 grid size-5 place-items-center rounded-full bg-accent text-xs font-extrabold text-[#12403c]">
                {active}
              </span>
            )}
          </Button>
        )}
        <Button
          type="submit"
          variant="primary"
          icon="search"
          className="size-12 shrink-0 px-0 xl:order-last xl:w-auto xl:px-5"
          aria-label={t("ui.apply")}
        >
          <span className="hidden xl:inline">{t("ui.apply")}</span>
        </Button>
        {children && (
          <div
            className={cn(
              "grid basis-full grid-cols-1 gap-2.5 sm:grid-cols-2 xl:contents",
              open ? "" : "hidden",
            )}
          >
            {children}
          </div>
        )}
      </form>
    </Card>
  );
}
