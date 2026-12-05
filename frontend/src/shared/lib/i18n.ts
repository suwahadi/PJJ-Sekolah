import messages from "../../locales/id.json";

export type MessageKey = keyof typeof messages;

export function t(key: MessageKey, params?: Record<string, string | number>): string {
  const template: string = messages[key];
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
