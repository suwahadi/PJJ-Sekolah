import type { Role } from "../../shared/api/types";
import type { MessageKey } from "../../shared/lib/i18n";
import type { IconName } from "../../shared/ui/icon";

export interface NavItem {
  to: string;
  label: MessageKey;
  icon: IconName;
  mobile?: boolean;
  end?: boolean;
}

const home: NavItem = { to: "/", label: "nav.home", icon: "home", mobile: true, end: true };

export const navigation: Record<Role, NavItem[]> = {
  student: [home],
  teacher: [home],
  admin: [home],
};

export const accountItem: NavItem = { to: "/account", label: "nav.account", icon: "user", mobile: true };
