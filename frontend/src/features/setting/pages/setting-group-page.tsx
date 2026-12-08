import { useState } from "react";
import { useNavigate, useParams } from "react-router";

import type { SettingGroup } from "../../../shared/api/types";
import { fieldError } from "../../../shared/lib/errors";
import { cn } from "../../../shared/lib/cn";
import { t, tOr } from "../../../shared/lib/i18n";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { FormCard } from "../../../shared/ui/form";
import { PageHeader } from "../../../shared/ui/layout";
import { Alert } from "../../../shared/ui/surface";
import { useSaveSettings, useSettingGroups } from "../api/settings";
import { groupLabel, isVisible } from "../components/groups";
import { SettingField, settingSpan } from "../components/setting-field";

function initialValues(group: SettingGroup): Record<string, unknown> {
  return Object.fromEntries(group.items.map((item) => [item.key, item.kind === "secret" ? "" : item.value]));
}

function GroupForm({ group }: { group: SettingGroup }) {
  const navigate = useNavigate();
  const save = useSaveSettings(group.group);
  const [values, setValues] = useState(() => initialValues(group));
  const [saved, setSaved] = useState(false);
  const original = initialValues(group);

  const submit = () => {
    const changed = Object.fromEntries(
      group.items
        .filter((item) => !item.read_only)
        .filter((item) => JSON.stringify(values[item.key]) !== JSON.stringify(original[item.key]))
        .map((item) => [item.key, values[item.key]]),
    );
    if (Object.keys(changed).length === 0) {
      setSaved(true);
      return;
    }
    save.mutate(changed, {
      onSuccess: (next) => {
        setValues(initialValues(next));
        setSaved(true);
      },
    });
  };

  return (
    <FormCard
      onSubmit={submit}
      error={save.error}
      pending={save.isPending}
      submitLabel={t("ui.save")}
      onCancel={() => void navigate("/admin/settings")}
    >
      {saved && !save.isPending && <Alert tone="ok">{t("setting.saved")}</Alert>}
      <div className="grid items-start gap-x-5 gap-y-5 sm:grid-cols-2 xl:grid-cols-3">
        {group.items
          .filter((item) => isVisible(item.key, values))
          .map((item) => (
            <div key={item.key} className={cn("min-w-0", settingSpan(item))}>
              <SettingField
                item={item}
                value={values[item.key]}
                onChange={(value) => {
                  setSaved(false);
                  setValues((prev) => ({ ...prev, [item.key]: value }));
                }}
                error={fieldError(save.error, item.key)}
              />
            </div>
          ))}
      </div>
    </FormCard>
  );
}

export default function SettingGroupPage() {
  const { group = "" } = useParams();
  const groups = useSettingGroups();
  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        crumbs={[{ label: t("nav.settings"), to: "/admin/settings" }]}
        title={groupLabel(group)}
        description={tOr(`setting.group.${group}.intro`, "")}
      />
      <QueryView query={groups}>
        {(items) => {
          const found = items.find((item) => item.group === group);
          return found ? (
            <GroupForm key={found.group} group={found} />
          ) : (
            <EmptyState icon="settings" title={t("app.not_found")} />
          );
        }}
      </QueryView>
    </div>
  );
}
