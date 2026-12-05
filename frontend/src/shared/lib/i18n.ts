import core from "virtual:messages/core";

export type MessageKey = keyof typeof import("../../locales/id.json");

const messages: Record<string, string> = { ...core };

export function registerMessages(extra: Record<string, string>) {
  Object.assign(messages, extra);
}

export function t(key: MessageKey, params?: Record<string, string | number>): string {
  const template = messages[key] ?? key;
  if (!params) {
    return template;
  }
  return template.replace(/\{(\w+)\}/g, (match, name: string) => {
    const value = params[name];
    return value === undefined ? match : String(value);
  });
}

export function hasMessage(key: string): key is MessageKey {
  return Object.hasOwn(messages, key);
}

export function tOr(key: string, fallback: string, params?: Record<string, string | number>): string {
  return hasMessage(key) ? t(key, params) : fallback;
}

export function withTeacherMessages<T>(load: () => Promise<T>): () => Promise<T> {
  return () => import("./teacher-messages").then(load);
}

export function withAdminMessages<T>(load: () => Promise<T>): () => Promise<T> {
  return () => Promise.all([import("./admin-messages"), import("./teacher-messages")]).then(load);
}
