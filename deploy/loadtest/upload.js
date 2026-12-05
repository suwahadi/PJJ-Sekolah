import exec from "k6/execution";
import http from "k6/http";
import { check } from "k6";
import { Trend } from "k6/metrics";
import { API, PASSWORD, RUN, STUDENTS, apiErrors, call, insecureSkipTLSVerify, summaryTrendStats, login, nisn, uuid } from "./lib.js";

const WINDOW_SECONDS = Number(__ENV.WINDOW_SECONDS || 120);
const FILE_KB = Number(__ENV.FILE_KB || 1024);
const OFFSET = Number(__ENV.OFFSET || 0);
const uploadTime = new Trend("upload_ms", true);
const submitTime = new Trend("submission_ms", true);

export const options = {
  insecureSkipTLSVerify,
  summaryTrendStats,
  scenarios: {
    rush: {
      executor: "constant-arrival-rate",
      rate: STUDENTS,
      timeUnit: `${WINDOW_SECONDS}s`,
      duration: `${WINDOW_SECONDS}s`,
      preAllocatedVUs: Math.min(STUDENTS, Number(__ENV.MAX_VUS || 300)),
      maxVUs: STUDENTS,
    },
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    checks: ["rate>0.99"],
    upload_ms: ["p(95)<10000"],
    submission_ms: ["p(95)<1000"],
  },
};

function pdfBytes(kilobytes) {
  const header = "%PDF-1.4\n";
  const footer = "\n%%EOF\n";
  const size = Math.max(kilobytes * 1024, header.length + footer.length);
  const bytes = new Uint8Array(size);
  for (let i = 0; i < header.length; i += 1) {
    bytes[i] = header.charCodeAt(i);
  }
  for (let i = header.length; i < size - footer.length; i += 1) {
    bytes[i] = 32 + ((i * 7) % 90);
  }
  for (let i = 0; i < footer.length; i += 1) {
    bytes[size - footer.length + i] = footer.charCodeAt(i);
  }
  return bytes.buffer;
}

const document = pdfBytes(FILE_KB);

function findAssignment(session) {
  const classrooms = call(session, "GET", "classrooms", undefined, { name: "classrooms" });
  if (!classrooms) {
    return null;
  }
  const classroom = classrooms.data.find((item) => item.subject_name === `Uji Beban ${RUN}`);
  if (!classroom) {
    return null;
  }
  const assignments = call(session, "GET", `classrooms/${classroom.id}/assignments`, undefined, {
    name: "assignments",
  });
  if (!assignments) {
    return null;
  }
  return assignments.data.find((item) => item.title === `Tugas beban ${RUN}`) || null;
}

export default function () {
  const index = OFFSET + (exec.scenario.iterationInTest % STUDENTS);
  const session = login(nisn(index), PASSWORD);
  if (!session) {
    return;
  }
  const assignment = findAssignment(session);
  if (!assignment) {
    return;
  }
  const res = http.post(
    `${API}/uploads?purpose=submission`,
    { file: http.file(document, `tugas-${index}.pdf`, "application/pdf") },
    {
      jar: new http.CookieJar(),
      cookies: { pjj_session: session.token, pjj_csrf: session.csrf },
      headers: { "X-CSRF-Token": session.csrf },
      tags: { name: "upload" },
      timeout: "15m",
    },
  );
  const uploaded = check(res, { "upload ok": (r) => r.status === 201 });
  if (!uploaded) {
    apiErrors.add(1, { name: "upload", status: String(res.status) });
    return;
  }
  uploadTime.add(res.timings.duration);
  const submitted = call(
    session,
    "POST",
    `assignments/${assignment.id}/submissions`,
    { text: "Jawaban terlampir.", file_ids: [res.json("data.id")] },
    { name: "submit_assignment", headers: { "Idempotency-Key": uuid() } },
  );
  if (submitted) {
    submitTime.add(submitted.res.timings.duration);
  }
}
