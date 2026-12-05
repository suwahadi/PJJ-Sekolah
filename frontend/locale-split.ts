import type { Plugin } from "vite";

import messages from "./src/locales/id.json" with { type: "json" };

const PREFIX = "virtual:messages/";
const RESOLVED = "\0" + PREFIX;

export const adminNamespaces = [
  "academic",
  "admin_home",
  "audit",
  "backup",
  "import",
  "setting",
  "system",
  "teaching",
  "users",
];

function isAdminKey(key: string): boolean {
  return adminNamespaces.includes(key.split(".")[0] ?? "");
}

export function localeSplit(): Plugin {
  return {
    name: "pjj-locale-split",
    resolveId(id) {
      return id.startsWith(PREFIX) ? RESOLVED + id.slice(PREFIX.length) : null;
    },
    load(id) {
      if (!id.startsWith(RESOLVED)) {
        return null;
      }
      const part = id.slice(RESOLVED.length);
      const selected = Object.fromEntries(
        Object.entries(messages).filter(([key]) => (part === "admin" ? isAdminKey(key) : !isAdminKey(key))),
      );
      return `export default ${JSON.stringify(selected)};`;
    },
  };
}
