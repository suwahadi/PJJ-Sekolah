import { ApiClient } from "./api.ts";
import { PASSWORD, type Seed } from "./fixtures.ts";

interface Created {
  id: string;
}

interface Account {
  user: { id: string };
  initial_password: string;
}

interface Classroom {
  id: string;
  subject_id: string;
}

function iso(offsetMinutes: number): string {
  return new Date(Date.now() + offsetMinutes * 60_000).toISOString().replace(/\.\d{3}Z$/, "Z");
}

async function activate(identifier: string, initial: string): Promise<ApiClient> {
  const first = await ApiClient.signIn(identifier, initial);
  await first.call("PUT", "auth/password", { current_password: initial, new_password: PASSWORD });
  await first.dispose();
  return ApiClient.signIn(identifier, PASSWORD);
}

async function createQuestion(
  teacher: ApiClient,
  subjectId: string,
  body: string,
  options: string[],
  correct: string,
) {
  return teacher.call<Created>("POST", `subjects/${subjectId}/questions`, {
    type: "mcq",
    difficulty: "easy",
    body,
    weight: 1,
    options: options.map((option) => ({ body: option, is_correct: option === correct })),
  });
}

async function createQuiz(
  teacher: ApiClient,
  classroomId: string,
  title: string,
  questionIds: string[],
  limit: number,
) {
  return teacher.call<Created>("POST", `classrooms/${classroomId}/quizzes`, {
    title,
    instructions: "",
    opens_at: iso(-60),
    closes_at: iso(24 * 60),
    duration_minutes: 30,
    max_attempts: 1,
    shuffle_questions: true,
    shuffle_options: true,
    show_score: true,
    show_review: true,
    selection_mode: "manual",
    question_ids: questionIds,
    anti_cheat: {
      violation_limit: limit,
      require_fullscreen: false,
      watermark: true,
      block_copy: true,
      count_devtools: false,
    },
    status: "published",
  });
}

export default async function globalSetup(): Promise<void> {
  const initialAdmin = process.env.E2E_ADMIN_PASSWORD;
  if (!initialAdmin) {
    throw new Error("E2E_ADMIN_PASSWORD is not set");
  }
  const admin = await activate("admin", initialAdmin);
  await admin.call("PATCH", "admin/settings/backup", {
    values: { "backup.enabled": false, "backup.include_files": false },
  });
  const year = await admin.call<Created>("POST", "admin/academic-years", {
    name: "2026/2027",
    starts_on: "2026-07-13",
    ends_on: "2027-06-30",
  });
  const semester = await admin.call<Created>("POST", "admin/semesters", {
    academic_year_id: year.id,
    term: 1,
    starts_on: "2026-07-13",
    ends_on: "2026-12-19",
  });
  await admin.call("POST", `admin/semesters/${semester.id}/activate`, {});
  const klass = await admin.call<Created>("POST", "admin/classes", {
    academic_year_id: year.id,
    grade_level: 8,
    name: "8A",
  });
  const subject = await admin.call<Created>("POST", "admin/subjects", { code: "MTK", name: "Matematika" });
  const teacherNip = "198001012005011001";
  const teacher = await admin.call<Account>("POST", "admin/teachers", {
    nip: teacherNip,
    full_name: "Rina Kartika",
    gender: "female",
  });
  const student = { nisn: "0081234567", name: "Ahmad Fauzan" };
  const studentAccount = await admin.call<Account>("POST", "admin/students", {
    nisn: student.nisn,
    full_name: student.name,
    gender: "male",
    class_id: klass.id,
  });
  const fresh = await admin.call<Account>("POST", "admin/students", {
    nisn: "0081234568",
    full_name: "Siti Nurhaliza",
    gender: "female",
    class_id: klass.id,
  });
  await admin.call("POST", "admin/teaching-assignments", {
    semester_id: semester.id,
    class_id: klass.id,
    subject_id: subject.id,
    teacher_id: teacher.user.id,
  });
  await admin.dispose();

  const teacherClient = await activate(teacherNip, teacher.initial_password);
  const [classroom] = await teacherClient.call<Classroom[]>("GET", "classrooms");
  if (!classroom) {
    throw new Error("teaching assignment did not create a classroom");
  }
  const assignment = await teacherClient.call<Created>("POST", `classrooms/${classroom.id}/assignments`, {
    title: "Latihan Persamaan Linear",
    instructions: "Tulis langkah penyelesaian dengan lengkap.",
    due_at: iso(2 * 24 * 60),
    max_score: 100,
    submission_type: "text",
    allow_late: true,
    status: "published",
  });
  const first = await createQuestion(
    teacherClient,
    classroom.subject_id,
    "Nilai x dari 2x + 4 = 10 adalah ...",
    ["2", "3", "4", "7"],
    "3",
  );
  const second = await createQuestion(
    teacherClient,
    classroom.subject_id,
    "Hasil dari -8 + 5 adalah ...",
    ["-13", "-3", "3", "13"],
    "-3",
  );
  const quiz = await createQuiz(
    teacherClient,
    classroom.id,
    "Kuis Persamaan Linear",
    [first.id, second.id],
    3,
  );
  const strict = await createQuiz(teacherClient, classroom.id, "Kuis Ketat", [first.id], 1);
  const offline = await createQuiz(
    teacherClient,
    classroom.id,
    "Kuis Sinyal Lemah",
    [first.id, second.id],
    3,
  );
  await teacherClient.dispose();

  const studentClient = await activate(student.nisn, studentAccount.initial_password);
  await studentClient.dispose();

  const value: Seed = {
    classroomId: classroom.id,
    assignmentId: assignment.id,
    quizId: quiz.id,
    strictQuizId: strict.id,
    offlineQuizId: offline.id,
    student,
    freshStudent: { nisn: "0081234568", password: fresh.initial_password },
    teacher: { nip: teacherNip },
    className: "8A",
  };
  process.env.E2E_SEED = JSON.stringify(value);
}
