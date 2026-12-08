import exec from "k6/execution";
import http from "k6/http";
import { fail } from "k6";
import {
  API,
  PASSWORD,
  RUN,
  STUDENTS,
  call,
  classCount,
  classIndex,
  insecureSkipTLSVerify,
  summaryTrendStats,
  iso,
  login,
  mustLogin,
  nisn,
} from "./lib.js";

const ADMIN_USERNAME = __ENV.ADMIN_USERNAME || "admin";
const ADMIN_PASSWORD = __ENV.ADMIN_PASSWORD || "";
const ADMIN_NEW_PASSWORD = __ENV.ADMIN_NEW_PASSWORD || PASSWORD;
const QUESTIONS = Number(__ENV.QUESTIONS || 20);
const GRADE = Number(__ENV.GRADE || 8);
const QUIZ_MINUTES = Number(__ENV.QUIZ_MINUTES || 90);

export const options = {
  insecureSkipTLSVerify,
  summaryTrendStats,
  setupTimeout: "30m",
  scenarios: {
    students: {
      executor: "shared-iterations",
      vus: Number(__ENV.SEED_VUS || 8),
      iterations: STUDENTS,
      maxDuration: "60m",
    },
  },
  thresholds: { checks: ["rate>0.99"] },
};

function changePassword(session, current, next) {
  const res = http.put(`${API}/auth/password`, JSON.stringify({ current_password: current, new_password: next }), {
    jar: new http.CookieJar(),
    cookies: { pjj_session: session.token, pjj_csrf: session.csrf },
    headers: { "Content-Type": "application/json", "X-CSRF-Token": session.csrf },
    timeout: "60s",
  });
  if (res.status !== 200 && res.status !== 204) {
    fail(`password change failed: ${res.status} ${String(res.body).slice(0, 200)}`);
  }
  const token = res.cookies.pjj_session && res.cookies.pjj_session[0];
  const csrf = res.cookies.pjj_csrf && res.cookies.pjj_csrf[0];
  return token && csrf ? { token: token.value, csrf: csrf.value, user: session.user } : session;
}

function adminSession() {
  let session = login(ADMIN_USERNAME, ADMIN_NEW_PASSWORD, true);
  if (!session) {
    session = mustLogin(ADMIN_USERNAME, ADMIN_PASSWORD);
    session = changePassword(session, ADMIN_PASSWORD, ADMIN_NEW_PASSWORD);
  }
  return session;
}

function activeSemester(admin) {
  const semesters = call(admin, "GET", "admin/semesters", undefined, { required: true }).data;
  const active = semesters.find((semester) => semester.is_active);
  if (active) {
    return active;
  }
  const year = call(
    admin,
    "POST",
    "admin/academic-years",
    { name: "2026/2027", starts_on: "2026-07-13", ends_on: "2027-06-30" },
    { required: true },
  ).data;
  const semester = call(
    admin,
    "POST",
    "admin/semesters",
    { academic_year_id: year.id, term: 1, starts_on: "2026-07-13", ends_on: "2026-12-19" },
    { required: true },
  ).data;
  call(admin, "POST", `admin/semesters/${semester.id}/activate`, {}, { required: true });
  return Object.assign({}, semester, { academic_year_id: year.id });
}

function createQuestions(teacher, subjectId) {
  const ids = [];
  for (let i = 0; i < QUESTIONS; i += 1) {
    const options = ["A", "B", "C", "D"].map((label, position) => ({
      body: `Pilihan ${label} untuk soal ${i + 1}`,
      is_correct: position === i % 4,
    }));
    const created = call(
      teacher,
      "POST",
      `subjects/${subjectId}/questions`,
      { type: "mcq", difficulty: "medium", body: `Soal beban ${RUN} nomor ${i + 1}`, weight: 1, options },
      { required: true },
    ).data;
    ids.push(created.id);
  }
  return ids;
}

function createQuiz(teacher, classroomId, questionIds) {
  return call(
    teacher,
    "POST",
    `classrooms/${classroomId}/quizzes`,
    {
      title: `Uji beban ${RUN}`,
      instructions: "",
      opens_at: iso(-5),
      closes_at: iso(QUIZ_MINUTES + 60),
      duration_minutes: QUIZ_MINUTES,
      max_attempts: 1,
      shuffle_questions: true,
      shuffle_options: true,
      show_score: false,
      show_review: false,
      selection_mode: "manual",
      question_ids: questionIds,
      anti_cheat: {
        violation_limit: 50,
        require_fullscreen: false,
        watermark: true,
        block_copy: true,
        count_devtools: false,
      },
      status: "published",
    },
    { required: true },
  ).data;
}

function createAssignment(teacher, classroomId) {
  return call(
    teacher,
    "POST",
    `classrooms/${classroomId}/assignments`,
    {
      title: `Tugas beban ${RUN}`,
      instructions: "Unggah hasil kerja.",
      due_at: iso(24 * 60),
      max_score: 100,
      submission_type: "both",
      allow_late: true,
      status: "published",
    },
    { required: true },
  ).data;
}

export function setup() {
  const admin = adminSession();
  const semester = activeSemester(admin);
  const classes = [];
  for (let i = 0; i < classCount(); i += 1) {
    const created = call(
      admin,
      "POST",
      "admin/classes",
      { academic_year_id: semester.academic_year_id, grade_level: GRADE, name: `${RUN.toUpperCase()}-${i + 1}` },
      { required: true },
    ).data;
    classes.push(created.id);
  }
  const subject = call(
    admin,
    "POST",
    "admin/subjects",
    { code: `B${RUN.toUpperCase()}`.slice(0, 16), name: `Uji Beban ${RUN}` },
    { required: true },
  ).data;
  const teacherNip = `G${RUN}${nisn(0)}`.slice(0, 32);
  const teacher = call(
    admin,
    "POST",
    "admin/teachers",
    { nip: teacherNip, full_name: `Guru Beban ${RUN}`, gender: "female" },
    { required: true },
  ).data;
  for (const classId of classes) {
    call(
      admin,
      "POST",
      "admin/teaching-assignments",
      { semester_id: semester.id, class_id: classId, subject_id: subject.id, teacher_id: teacher.user.id },
      { required: true },
    );
  }
  let teacherSession = mustLogin(teacherNip, teacher.initial_password);
  teacherSession = changePassword(teacherSession, teacher.initial_password, PASSWORD);
  const classrooms = call(teacherSession, "GET", "classrooms", undefined, { required: true }).data.filter(
    (classroom) => classroom.subject_id === subject.id,
  );
  const questionIds = createQuestions(teacherSession, subject.id);
  for (const classroom of classrooms) {
    createQuiz(teacherSession, classroom.id, questionIds);
    createAssignment(teacherSession, classroom.id);
  }
  return { admin, classes, teacherNip };
}

export default function (data) {
  const index = exec.scenario.iterationInTest;
  const classId = data.classes[classIndex(index)];
  const identifier = nisn(index);
  const account = call(
    data.admin,
    "POST",
    "admin/students",
    { nisn: identifier, full_name: `Siswa Beban ${index + 1}`, gender: index % 2 === 0 ? "male" : "female", class_id: classId },
    { required: true, name: "create_student" },
  ).data;
  const session = mustLogin(identifier, account.initial_password);
  changePassword(session, account.initial_password, PASSWORD);
}
