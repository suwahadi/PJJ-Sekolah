import { tOr } from "../../../shared/lib/i18n";
import type { IconName } from "../../../shared/ui/icon";

export const groupIcons: Record<string, IconName> = {
  branding: "school",
  school: "home",
  academic: "calendar",
  grading: "award",
  auth: "key",
  schedule: "clock",
  attendance: "attendance",
  exam: "shield",
  upload: "upload",
  mail: "send",
  notify: "bell",
  risk: "alert",
  backup: "database",
  retention: "list",
  system: "settings",
  storage: "layers",
  ratelimit: "chart",
};

export function groupLabel(group: string): string {
  return tOr(`setting.group.${group}`, group);
}

const visibility: Record<string, (values: Record<string, unknown>) => boolean> = {
  "mail.smtp.host": (values) => values["mail.provider"] === "smtp",
  "mail.smtp.port": (values) => values["mail.provider"] === "smtp",
  "mail.smtp.username": (values) => values["mail.provider"] === "smtp",
  "mail.smtp.password": (values) => values["mail.provider"] === "smtp",
  "mail.smtp.security": (values) => values["mail.provider"] === "smtp",
  "mail.brevo.api_key": (values) => values["mail.provider"] === "brevo",
  "backup.weekday": (values) => values["backup.frequency"] === "weekly",
  "storage.external.endpoint": (values) => values["storage.driver"] === "external",
  "storage.external.region": (values) => values["storage.driver"] === "external",
  "storage.external.bucket": (values) => values["storage.driver"] === "external",
  "storage.external.access_key": (values) => values["storage.driver"] === "external",
  "storage.external.secret_key": (values) => values["storage.driver"] === "external",
  "system.maintenance_message": (values) => values["system.maintenance_mode"] === true,
};

export function isVisible(key: string, values: Record<string, unknown>): boolean {
  return visibility[key]?.(values) ?? true;
}
