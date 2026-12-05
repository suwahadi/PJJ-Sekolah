import http from "k6/http";
import { check, fail } from "k6";
import { Counter, Trend } from "k6/metrics";

export const BASE_URL = (__ENV.BASE_URL || "https://localhost").replace(/\/$/, "");
export const API = `${BASE_URL}/api/v1`;
export const PASSWORD = __ENV.STUDENT_PASSWORD || "Beban#2026uji";
export const STUDENTS = Number(__ENV.STUDENTS || 2000);
export const CLASS_SIZE = Number(__ENV.CLASS_SIZE || 40);
export const NISN_BASE = Number(__ENV.NISN_BASE || 7700000000);
export const RUN = __ENV.RUN || "lt";

export const clockSkew = new Trend("server_clock_skew_ms");
export const apiErrors = new Counter("api_errors");

export function nisn(index) {
  return String(NISN_BASE + index).padStart(10, "0");
}

export function uuid() {
  const bytes = new Uint8Array(16);
  for (let i = 0; i < 16; i += 1) {
    bytes[i] = Math.floor(Math.random() * 256);
  }
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}

function trackServerTime(res) {
  const header = res.headers["X-Server-Time"];
  if (header) {
    clockSkew.add(Math.abs(Date.now() - Date.parse(header)));
  }
}

function requestParams(session, opts) {
  const headers = Object.assign({ "Content-Type": "application/json" }, opts.headers);
  const cookies = {};
  if (session) {
    headers["X-CSRF-Token"] = session.csrf;
    cookies.pjj_session = session.token;
    cookies.pjj_csrf = session.csrf;
  }
  const tags = { name: opts.name || "api" };
  return { jar: new http.CookieJar(), cookies, headers, tags, timeout: opts.timeout || "60s" };
}

export function call(session, method, path, body, options) {
  const opts = options || {};
  let payload = null;
  if (body !== undefined && body !== null) {
    payload = typeof body === "string" ? body : JSON.stringify(body);
  }
  const res = http.request(method, `${API}/${path}`, payload, requestParams(session, opts));
  trackServerTime(res);
  const expected = opts.expect || [200, 201, 204];
  const ok = check(res, { [`${opts.name || method} ok`]: (r) => expected.includes(r.status) });
  if (!ok) {
    apiErrors.add(1, { name: opts.name || "api", status: String(res.status) });
    if (opts.required) {
      fail(`${method} ${path} -> ${res.status} ${String(res.body).slice(0, 300)}`);
    }
    return null;
  }
  if (!res.body || res.status === 204) {
    return { res, data: null };
  }
  return { res, data: res.json("data") };
}

export function login(identifier, password, silent) {
  const res = http.post(`${API}/auth/login`, JSON.stringify({ identifier, password }), {
    jar: new http.CookieJar(),
    headers: { "Content-Type": "application/json" },
    tags: { name: "login" },
    timeout: "60s",
  });
  trackServerTime(res);
  if (silent && res.status !== 200) {
    return null;
  }
  const ok = check(res, { "login ok": (r) => r.status === 200 });
  if (!ok) {
    apiErrors.add(1, { name: "login", status: String(res.status) });
    return null;
  }
  const session = res.cookies.pjj_session && res.cookies.pjj_session[0];
  const csrf = res.cookies.pjj_csrf && res.cookies.pjj_csrf[0];
  if (!session || !csrf) {
    apiErrors.add(1, { name: "login", status: "no_cookie" });
    return null;
  }
  return { token: session.value, csrf: csrf.value, user: res.json("data.user") };
}

export function mustLogin(identifier, password) {
  const session = login(identifier, password);
  if (!session) {
    fail(`login failed for ${identifier}`);
  }
  return session;
}

export function iso(offsetMinutes) {
  return new Date(Date.now() + offsetMinutes * 60000).toISOString().replace(/\.\d{3}Z$/, "Z");
}

export function classIndex(index) {
  return Math.floor(index / CLASS_SIZE);
}

export function classCount() {
  return Math.ceil(STUDENTS / CLASS_SIZE);
}

export const insecureSkipTLSVerify = __ENV.INSECURE_TLS === "1";

export const summaryTrendStats = ["avg", "min", "med", "p(90)", "p(95)", "p(99)", "max"];
