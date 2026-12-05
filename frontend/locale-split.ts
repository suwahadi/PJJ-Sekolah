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

export const teacherNamespaces = ["homeroom", "question", "report"];

function partOf(key: string): "admin" | "teacher" | "core" {
  const namespace = key.split(".")[0] ?? "";
  if (adminNamespaces.includes(namespace)) {
    return "admin";
  }
  return teacherNamespaces.includes(namespace) ? "teacher" : "core";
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
      const selected = Object.fromEntries(Object.entries(messages).filter(([key]) => partOf(key) === part));
      return `export default ${JSON.stringify(selected)};`;
    },
  };
}
