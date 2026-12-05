import { syncFromHeader } from "../lib/server-clock";

const API_BASE = "/api/v1";
const CSRF_COOKIE = "pjj_csrf";

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly fields: Record<string, string>;

  constructor(status: number, code: string, message: string, fields: Record<string, string> = {}) {
    super(message);
    this.status = status;
    this.code = code;
    this.fields = fields;
  }
}

export class NetworkError extends Error {}

type Method = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";

export interface RequestOptions {
  body?: unknown;
  idempotencyKey?: string;
  signal?: AbortSignal;
  keepalive?: boolean;
}

export function readCookie(name: string): string | null {
  const prefix = `${name}=`;
  for (const part of document.cookie.split(";")) {
    const trimmed = part.trim();
    if (trimmed.startsWith(prefix)) {
      return decodeURIComponent(trimmed.slice(prefix.length));
    }
  }
  return null;
}

export interface Envelope<T, M = unknown> {
  data: T;
  meta?: M;
}

interface ErrorEnvelope {
  error?: { code?: string; message?: string; fields?: Record<string, string> };
}

export async function request<T>(
  method: Method,
  path: string,
  options: RequestOptions = {},
): Promise<Envelope<T>> {
  const headers: Record<string, string> = { Accept: "application/json" };
  const isForm = options.body instanceof FormData;
  if (options.body !== undefined && !isForm) {
    headers["Content-Type"] = "application/json";
  }
  if (method !== "GET") {
    const csrf = readCookie(CSRF_COOKIE);
    if (csrf) {
      headers["X-CSRF-Token"] = csrf;
    }
  }
  if (options.idempotencyKey) {
    headers["Idempotency-Key"] = options.idempotencyKey;
  }
  const startedAt = Date.now();
  let response: Response;
  try {
    response = await fetch(`${API_BASE}${path}`, {
      method,
      headers,
      credentials: "same-origin",
      body:
        options.body === undefined
          ? null
          : isForm
            ? (options.body as FormData)
            : JSON.stringify(options.body),
      signal: options.signal ?? null,
      keepalive: options.keepalive ?? false,
    });
  } catch (cause) {
    throw new NetworkError(String(cause));
  }
  syncFromHeader(response.headers.get("X-Server-Time"), startedAt, Date.now());
  if (response.status === 204) {
    return { data: undefined as T };
  }
  const payload: unknown = await response.json().catch(() => ({}));
  if (!response.ok) {
    const error = (payload as ErrorEnvelope).error ?? {};
    throw new ApiError(
      response.status,
      error.code ?? "common.internal",
      error.message ?? "",
      error.fields ?? {},
    );
  }
  return payload as Envelope<T>;
}

export function query(params: Record<string, string | number | boolean | null | undefined>): string {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null && value !== "") {
      search.set(key, String(value));
    }
  }
  const text = search.toString();
  return text ? `?${text}` : "";
}

export const api = {
  get: <T>(path: string, signal?: AbortSignal) =>
    request<T>("GET", path, signal ? { signal } : {}).then((r) => r.data),
  page: <T, M>(path: string) => request<T>("GET", path).then((r) => r as Envelope<T, M>),
  upload: <T>(path: string, form: FormData) => request<T>("POST", path, { body: form }).then((r) => r.data),
  post: <T>(path: string, body?: unknown, idempotencyKey?: string) =>
    request<T>("POST", path, { body, ...(idempotencyKey ? { idempotencyKey } : {}) }).then((r) => r.data),
  put: <T>(path: string, body?: unknown, idempotencyKey?: string) =>
    request<T>("PUT", path, { body, ...(idempotencyKey ? { idempotencyKey } : {}) }).then((r) => r.data),
  patch: <T>(path: string, body?: unknown) => request<T>("PATCH", path, { body }).then((r) => r.data),
  delete: <T>(path: string) => request<T>("DELETE", path).then((r) => r.data),
};
