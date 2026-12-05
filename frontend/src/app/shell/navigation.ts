import type { User } from "../../shared/api/types";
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
const questionBank: NavItem = {
  to: "/question-bank",
  label: "nav.question_bank",
  short: "nav.question_bank_short",
  icon: "layers",
  mobile: true,
};
const homeroom: NavItem = { to: "/homeroom", label: "nav.homeroom", icon: "users" };
const adminItems: NavItem[] = [
  home,
  { to: "/admin/users", label: "nav.users", icon: "users", mobile: true },
  {
    to: "/admin/academic",
    label: "nav.academic",
    short: "nav.academic_short",
    icon: "calendar",
    mobile: true,
  },
  { to: "/admin/reports", label: "nav.reports", short: "nav.reports_short", icon: "chart", mobile: true },
  { to: "/admin/teaching", label: "nav.teaching", icon: "book" },
  announcements,
  { to: "/admin/settings", label: "nav.settings", icon: "settings" },
  { to: "/admin/system", label: "nav.system", icon: "database" },
  { to: "/admin/audit", label: "nav.audit", icon: "list" },
];

export function navigationFor(user: Pick<User, "role" | "homeroom_class_id">): NavItem[] {
  switch (user.role) {
    case "student":
      return [home, classrooms, schedule, grades, announcements];
    case "teacher":
      return [
        home,
        classrooms,
        schedule,
        questionBank,
        announcements,
        ...(user.homeroom_class_id ? [homeroom] : []),
      ];
    case "admin":
      return adminItems;
  }
}

export const accountItem: NavItem = { to: "/account", label: "nav.account", icon: "user", mobile: true };
