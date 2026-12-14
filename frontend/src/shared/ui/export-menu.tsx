import { cn } from "../lib/cn";
import { buttonClass } from "./button";
import { Icon } from "./icon";

export function ExportMenu({ label, items }: { label: string; items: { label: string; href: string }[] }) {
  return (
    <details className="relative">
      <summary
        className={buttonClass("secondary", "md", "w-full list-none [&::-webkit-details-marker]:hidden")}
      >
        <Icon name="download" />
        {label}
      </summary>
      <div className="absolute left-0 z-20 mt-2 flex w-52 flex-col gap-1 rounded-xl border border-line bg-surface p-2 shadow-lg sm:right-0 sm:left-auto">
        {items.map((item) => (
          <a
            key={item.href}
            href={item.href}
            download
            onClick={(event) => event.currentTarget.closest("details")?.removeAttribute("open")}
            className="flex min-h-11 items-center gap-2 rounded-lg px-3 text-base font-semibold text-soft hover:bg-subtle"
          >
            <Icon name="download" />
            {item.label}
          </a>
        ))}
      </div>
    </details>
  );
}

export function DownloadButtons({
  items,
  className,
}: {
  items: { label: string; href: string }[];
  className?: string;
}) {
  return (
    <div className={cn("grid w-full grid-cols-2 gap-2 sm:flex sm:w-auto", className)}>
      {items.map((item) => (
        <a key={item.href} href={item.href} download className={buttonClass("secondary", "sm")}>
          <Icon name="download" />
          {item.label}
        </a>
      ))}
    </div>
  );
}
