import { useEffect, useState } from "react";

import type { NotificationPreferences } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { type MessageKey, t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { QueryView } from "../../../shared/ui/feedback";
import { CheckboxField } from "../../../shared/ui/field";
import { Alert, Card, CardTitle } from "../../../shared/ui/surface";
import { useNotificationPreferences, useUpdatePreferences } from "../api/notifications";
import { currentSubscription, disablePush, enablePush, pushSupported } from "../lib/push";

type Topic = NotificationPreferences["available"][number];

const topicLabels: Record<Topic, MessageKey> = {
  material_published: "notification.topic_material",
  assignment_published: "notification.topic_assignment",
  assignment_due: "notification.topic_due",
  grade_released: "notification.topic_grade",
  announcement: "notification.topic_announcement",
  attendance_opened: "notification.topic_attendance",
};

function PushToggle({ preferences }: { preferences: NotificationPreferences }) {
  const [active, setActive] = useState<boolean | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  useEffect(() => {
    void currentSubscription().then((subscription) => setActive(Boolean(subscription)));
  }, []);
  if (!preferences.push_enabled || !preferences.vapid_public_key) {
    return null;
  }
  if (!pushSupported()) {
    return <p className="text-sm text-muted">{t("notification.push_unsupported")}</p>;
  }
  const toggle = async () => {
    setBusy(true);
    setError(null);
    try {
      if (active) {
        await disablePush();
        setActive(false);
      } else {
        const granted = await enablePush(preferences.vapid_public_key);
        setActive(granted);
        if (!granted) {
          setError(t("notification.push_denied"));
        }
      }
    } catch (cause) {
      setError(errorMessage(cause));
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="flex flex-col gap-2 rounded-xl bg-subtle p-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="font-bold">{t("notification.push_title")}</p>
          <p className="text-sm text-muted">
            {active ? t("notification.push_on") : t("notification.push_off")}
          </p>
        </div>
        <Button
          size="sm"
          variant={active ? "secondary" : "primary"}
          onClick={() => void toggle()}
          disabled={busy || active === null}
        >
          {active ? t("notification.push_disable") : t("notification.push_enable")}
        </Button>
      </div>
      {error && <Alert tone="warn">{error}</Alert>}
    </div>
  );
}

export function NotificationSettings() {
  const preferences = useNotificationPreferences();
  const update = useUpdatePreferences();
  return (
    <Card className="flex flex-col gap-4 p-5">
      <CardTitle icon="bell">{t("notification.settings_title")}</CardTitle>
      <QueryView query={preferences}>
        {(data) => (
          <div className="flex flex-col gap-4">
            <PushToggle preferences={data} />
            <fieldset className="flex flex-col">
              <legend className="mb-1 text-[15px] font-semibold text-soft">
                {t("notification.topics_legend")}
              </legend>
              {data.available.map((topic) => (
                <CheckboxField
                  key={topic}
                  label={t(topicLabels[topic])}
                  checked={!data.muted.includes(topic)}
                  disabled={update.isPending}
                  onChange={(event) => {
                    const muted = event.target.checked
                      ? data.muted.filter((item) => item !== topic)
                      : [...data.muted, topic];
                    update.mutate({ muted });
                  }}
                />
              ))}
            </fieldset>
            <p className="text-sm text-muted">{t("notification.topics_hint")}</p>
          </div>
        )}
      </QueryView>
    </Card>
  );
}
