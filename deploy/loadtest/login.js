import exec from "k6/execution";
import { Trend } from "k6/metrics";
import { PASSWORD, STUDENTS, call, insecureSkipTLSVerify, summaryTrendStats, login, nisn } from "./lib.js";

const WINDOW_SECONDS = Number(__ENV.WINDOW_SECONDS || 60);
const OFFSET = Number(__ENV.OFFSET || 0);
const loginTime = new Trend("login_ms", true);

export const options = {
  insecureSkipTLSVerify,
  summaryTrendStats,
  scenarios: {
    burst: {
      executor: "constant-arrival-rate",
      rate: STUDENTS,
      timeUnit: `${WINDOW_SECONDS}s`,
      duration: `${WINDOW_SECONDS}s`,
      preAllocatedVUs: Math.min(STUDENTS, Number(__ENV.MAX_VUS || 400)),
      maxVUs: STUDENTS,
    },
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    checks: ["rate>0.99"],
    login_ms: ["p(95)<2000"],
  },
};

export default function () {
  const index = OFFSET + (exec.scenario.iterationInTest % STUDENTS);
  const started = Date.now();
  const session = login(nisn(index), PASSWORD);
  if (!session) {
    return;
  }
  loginTime.add(Date.now() - started);
  call(session, "GET", "auth/me", undefined, { name: "me" });
  call(session, "GET", "classrooms", undefined, { name: "classrooms" });
}
