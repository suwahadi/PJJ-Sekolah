import type { ReactNode } from "react";

import { usePublicSettings } from "../../../shared/hooks/use-branding";
import { t } from "../../../shared/lib/i18n";
import { Icon } from "../../../shared/ui/icon";

export function AuthLayout({
  title,
  intro,
  children,
}: {
  title: string;
  intro?: string;
  children: ReactNode;
}) {
  const settings = usePublicSettings();
  const school = settings.data?.["school.name"] || settings.data?.["branding.app_name"] || t("app.name");
  const hasLogo = Boolean(settings.data?.["branding.logo"]);
  return (
    <div className="flex min-h-dvh flex-col bg-brand md:items-center md:justify-center md:p-8">
      <div className="flex items-center gap-3 px-5 pt-8 pb-7 text-brand-on md:mb-6 md:p-0">
        <span className="grid size-12 shrink-0 place-items-center overflow-hidden rounded-xl bg-accent text-[#12403c]">
          {hasLogo ? (
            <img src="/api/v1/branding/icons/192.png" alt="" className="size-full object-cover" />
          ) : (
            <Icon name="school" className="size-6" />
          )}
        </span>
        <span>
          <span className="block text-lg leading-tight font-extrabold">{school}</span>
          <span className="block text-sm opacity-75">{t("app.tagline")}</span>
        </span>
      </div>
      <main className="flex-1 rounded-t-3xl bg-surface px-5 pt-7 pb-10 md:w-full md:max-w-md md:flex-none md:rounded-3xl md:px-8 md:py-8">
        <h1 className="text-2xl font-extrabold tracking-tight">{title}</h1>
        {intro && <p className="mt-2 text-[15px] leading-relaxed text-soft">{intro}</p>}
        <div className="mt-6">{children}</div>
      </main>
    </div>
  );
}
