import { cn } from "../../../shared/lib/cn";
import { ButtonLink } from "../../../shared/ui/button";
import type { IconName } from "../../../shared/ui/icon";

export interface QuickAction {
  to: string;
  icon: IconName;
  label: string;
  short?: string;
}

export function QuickActions({ links, primary }: { links: QuickAction[]; primary: QuickAction }) {
  const odd = links.length % 2 === 1;
  return (
    <div className="grid grid-cols-2 gap-2.5 sm:flex sm:flex-wrap">
      {links.map((link, index) => (
        <ButtonLink
          key={link.to}
          to={link.to}
          icon={link.icon}
          size="sm"
          className={cn(
            "whitespace-nowrap sm:min-h-12 sm:px-5 sm:text-base",
            odd && index === links.length - 1 && "col-span-2",
          )}
        >
          {link.short ? (
            <>
              <span className="sm:hidden">{link.short}</span>
              <span className="hidden sm:inline">{link.label}</span>
            </>
          ) : (
            link.label
          )}
        </ButtonLink>
      ))}
      <ButtonLink to={primary.to} icon={primary.icon} variant="primary" className="col-span-2">
        {primary.label}
      </ButtonLink>
    </div>
  );
}
