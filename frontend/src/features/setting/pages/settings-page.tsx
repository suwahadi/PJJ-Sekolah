import { Link } from "react-router";

import { t, tOr } from "../../../shared/lib/i18n";
import { QueryView } from "../../../shared/ui/feedback";
import { Icon } from "../../../shared/ui/icon";
import { PageHeader } from "../../../shared/ui/layout";
import { Card } from "../../../shared/ui/surface";
import { useSettingGroups } from "../api/settings";
import { groupIcons, groupLabel } from "../components/groups";

export default function SettingsPage() {
  const groups = useSettingGroups();
  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t("nav.settings")} description={t("setting.page_intro")} />
      <QueryView query={groups}>
        {(items) => (
          <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
            {items.map((group) => (
              <Link key={group.group} to={`/admin/settings/${group.group}`} className="group">
                <Card className="flex h-full items-start gap-4 p-4 transition-colors group-hover:border-line-strong">
                  <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-brand-soft text-brand-text">
                    <Icon name={groupIcons[group.group] ?? "settings"} />
                  </span>
                  <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                    <span className="font-extrabold text-brand-text">{groupLabel(group.group)}</span>
                    <span className="text-sm leading-snug text-muted">
                      {tOr(`setting.group.${group.group}.intro`, "")}
                    </span>
                  </span>
                  <Icon name="right" className="mt-3 size-5 text-muted" />
                </Card>
              </Link>
            ))}
          </div>
        )}
      </QueryView>
    </div>
  );
}
