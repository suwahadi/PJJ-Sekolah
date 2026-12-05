import { sleep } from "k6";
import { Trend } from "k6/metrics";
import { PASSWORD, RUN, STUDENTS, call, insecureSkipTLSVerify, summaryTrendStats, login, nisn, uuid } from "./lib.js";

const RAMP_SECONDS = Number(__ENV.RAMP_SECONDS || 60);
const ANSWER_INTERVAL = Number(__ENV.ANSWER_INTERVAL || 10);
const OFFSET = Number(__ENV.OFFSET || 0);

const quizStart = new Trend("quiz_start_ms", true);
const answerSave = new Trend("answer_save_ms", true);
const quizSubmit = new Trend("quiz_submit_ms", true);

export const options = {
  insecureSkipTLSVerify,
  summaryTrendStats,
  scenarios: {
    exam: {
      executor: "per-vu-iterations",
      vus: STUDENTS,
      iterations: 1,
      maxDuration: __ENV.MAX_DURATION || "30m",
    },
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    checks: ["rate>0.99"],
    answer_save_ms: ["p(95)<500"],
    quiz_start_ms: ["p(95)<2000"],
    "http_req_duration{name:login}": ["p(95)<3000"],
    "http_req_duration{name:classrooms}": ["p(95)<1000"],
    "http_req_duration{name:quizzes}": ["p(95)<1000"],
  },
};

function findQuiz(session) {
  const classrooms = call(session, "GET", "classrooms", undefined, { name: "classrooms" });
  if (!classrooms) {
    return null;
  }
  const classroom = classrooms.data.find((item) => item.subject_name === `Uji Beban ${RUN}`);
  if (!classroom) {
    return null;
  }
  const quizzes = call(session, "GET", `classrooms/${classroom.id}/quizzes`, undefined, { name: "quizzes" });
  if (!quizzes) {
    return null;
  }
  return quizzes.data.find((quiz) => quiz.title === `Uji beban ${RUN}`) || null;
}

export default function () {
  sleep(Math.random() * RAMP_SECONDS);
  const session = login(nisn(OFFSET + __VU - 1), PASSWORD);
  if (!session) {
    return;
  }
  const quiz = findQuiz(session);
  if (!quiz) {
    return;
  }
  const started = call(session, "POST", `quizzes/${quiz.id}/attempts`, {}, { name: "start_attempt" });
  if (!started) {
    return;
  }
  quizStart.add(started.res.timings.duration);
  const attempt = started.data.attempt;
  for (const item of started.data.items) {
    sleep(ANSWER_INTERVAL * (0.5 + Math.random()));
    const option = item.options[Math.floor(Math.random() * item.options.length)];
    const saved = call(
      session,
      "PUT",
      `attempts/${attempt.id}/answers/${item.id}`,
      { option_id: option.id, revision: 1 },
      { name: "save_answer", headers: { "Idempotency-Key": uuid() } },
    );
    if (saved) {
      answerSave.add(saved.res.timings.duration);
    }
  }
  const submitted = call(session, "POST", `attempts/${attempt.id}/submit`, {}, {
    name: "submit_attempt",
    headers: { "Idempotency-Key": uuid() },
  });
  if (submitted) {
    quizSubmit.add(submitted.res.timings.duration);
  }
}
