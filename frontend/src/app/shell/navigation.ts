import type { Role } from "../../shared/api/types";
import type { MessageKey } from "../../shared/lib/i18n";
import type { IconName } from "../../shared/ui/icon";

export interface NavItem {
  to: string;
  label: MessageKey;
  short?: MessageKey;
  icon: IconName;
  mobile?: boolean;
  end?: boolean;
}

const home: NavItem = { to: "/", label: "nav.home", icon: "home", mobile: true, end: true };
const classrooms: NavItem = {
  to: "/classrooms",
  label: "nav.classrooms",
  short: "nav.classrooms_short",
  icon: "book",
  mobile: true,
};
const schedule: NavItem = { to: "/schedule", label: "nav.schedule", icon: "calendar", mobile: true };
const grades: NavItem = { to: "/grades", label: "nav.grades", icon: "award", mobile: true };
const announcements: NavItem = { to: "/announcements", label: "nav.announcements", icon: "megaphone" };

export const navigation: Record<Role, NavItem[]> = {
  student: [home, classrooms, schedule, grades, announcements],
  teacher: [home, classrooms, schedule, { ...announcements, mobile: true }],
  admin: [home, { ...announcements, mobile: true }],
};

export const accountItem: NavItem = { to: "/account", label: "nav.account", icon: "user", mobile: true };
