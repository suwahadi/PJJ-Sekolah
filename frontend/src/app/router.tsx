import { lazy, type ReactNode } from "react";
import { createBrowserRouter } from "react-router";

import ChangePasswordPage from "../features/auth/pages/change-password-page";
import ForgotPasswordPage from "../features/auth/pages/forgot-password-page";
import LoginPage from "../features/auth/pages/login-page";
import HomePage from "../features/home/pages/home-page";
import { withAdminMessages, withTeacherMessages } from "../shared/lib/i18n";
import { RequireAuth } from "./guard";
import { NotFound } from "./not-found";
import { AppShell } from "./shell/app-shell";
import { Suspended } from "./suspended";

const AccountPage = lazy(() => import("../features/account/pages/account-page"));
const ClassroomListPage = lazy(() => import("../features/classroom/pages/classroom-list-page"));
const ClassroomLayout = lazy(() => import("../features/classroom/pages/classroom-layout"));
const MeetingsTab = lazy(() => import("../features/material/pages/meetings-tab"));
const MeetingPage = lazy(() => import("../features/material/pages/meeting-page"));
const AssignmentsTab = lazy(() => import("../features/assignment/pages/assignments-tab"));
const AssignmentPage = lazy(() => import("../features/assignment/pages/assignment-page"));
const QuizzesTab = lazy(() => import("../features/quiz/pages/quizzes-tab"));
const QuizPage = lazy(() => import("../features/quiz/pages/quiz-page"));
const AttemptPage = lazy(() => import("../features/quiz/pages/attempt-page"));
const GradesTab = lazy(() => import("../features/grading/pages/grades-tab"));
const MyGradesPage = lazy(() => import("../features/grading/pages/my-grades-page"));
const DiscussionsTab = lazy(() => import("../features/discussion/pages/discussions-tab"));
const ThreadPage = lazy(() => import("../features/discussion/pages/thread-page"));
const SchedulePage = lazy(() => import("../features/schedule/pages/schedule-page"));
const AnnouncementsPage = lazy(() => import("../features/announcement/pages/announcements-page"));
const AnnouncementPage = lazy(() => import("../features/announcement/pages/announcement-page"));
const NotificationsPage = lazy(() => import("../features/notification/pages/notifications-page"));
const MeetingFormPage = lazy(() => import("../features/material/pages/meeting-form-page"));
const AssignmentFormPage = lazy(() => import("../features/assignment/pages/assignment-form-page"));
const QuizFormPage = lazy(withTeacherMessages(() => import("../features/quiz/pages/quiz-form-page")));
const AttendanceTab = lazy(() => import("../features/attendance/pages/attendance-tab"));
const MembersTab = lazy(() => import("../features/classroom/pages/members-tab"));
const ScheduleTab = lazy(() => import("../features/schedule/pages/schedule-tab"));
const QuestionBankPage = lazy(
  withTeacherMessages(() => import("../features/questionbank/pages/question-bank-page")),
);
const QuestionFormPage = lazy(
  withTeacherMessages(() => import("../features/questionbank/pages/question-form-page")),
);
const QuestionImportPage = lazy(
  withTeacherMessages(() => import("../features/questionbank/pages/question-import-page")),
);
const AnnouncementFormPage = lazy(() => import("../features/announcement/pages/announcement-form-page"));
const ManagedAnnouncementsPage = lazy(
  () => import("../features/announcement/pages/managed-announcements-page"),
);
const HomeroomPage = lazy(withTeacherMessages(() => import("../features/homeroom/pages/homeroom-page")));
const NotificationRedirectPage = lazy(
  () => import("../features/notification/pages/notification-redirect-page"),
);

const AcademicPage = lazy(withAdminMessages(() => import("../features/academic/pages/academic-page")));
const TeachingPage = lazy(withAdminMessages(() => import("../features/academic/pages/teaching-page")));
const UsersPage = lazy(withAdminMessages(() => import("../features/user/pages/users-page")));
const UserPage = lazy(withAdminMessages(() => import("../features/user/pages/user-page")));
const ImportPage = lazy(withAdminMessages(() => import("../features/user/pages/import-page")));
const ReportsPage = lazy(withAdminMessages(() => import("../features/report/pages/reports-page")));
const SettingsPage = lazy(withAdminMessages(() => import("../features/setting/pages/settings-page")));
const SettingGroupPage = lazy(
  withAdminMessages(() => import("../features/setting/pages/setting-group-page")),
);
const SystemPage = lazy(withAdminMessages(() => import("../features/backup/pages/system-page")));
const AuditPage = lazy(withAdminMessages(() => import("../features/audit/pages/audit-page")));

function admin(element: ReactNode) {
  return <RequireAuth roles={["admin"]}>{element}</RequireAuth>;
}

function staff(element: ReactNode) {
  return <RequireAuth roles={["teacher", "admin"]}>{element}</RequireAuth>;
}

export const router = createBrowserRouter([
  { path: "/login", element: <LoginPage /> },
  { path: "/forgot-password", element: <ForgotPasswordPage /> },
  { path: "/reset-password", element: <ForgotPasswordPage /> },
  {
    path: "/change-password",
    element: (
      <RequireAuth>
        <ChangePasswordPage />
      </RequireAuth>
    ),
  },
  {
    path: "/attempts/:attemptId",
    element: (
      <RequireAuth roles={["student"]}>
        <Suspended>
          <AttemptPage />
        </Suspended>
      </RequireAuth>
    ),
  },
  {
    path: "/",
    element: (
      <RequireAuth>
        <AppShell />
      </RequireAuth>
    ),
    children: [
      { index: true, element: <HomePage /> },
      { path: "account", element: <AccountPage /> },
      { path: "classrooms", element: <ClassroomListPage /> },
      {
        path: "classrooms/:classroomId",
        element: <ClassroomLayout />,
        children: [
          { index: true, element: <MeetingsTab /> },
          { path: "assignments", element: <AssignmentsTab /> },
          { path: "quizzes", element: <QuizzesTab /> },
          { path: "grades", element: <GradesTab /> },
          { path: "discussions", element: <DiscussionsTab /> },
          { path: "attendance", element: staff(<AttendanceTab />) },
          { path: "members", element: staff(<MembersTab />) },
          { path: "schedule", element: staff(<ScheduleTab />) },
        ],
      },
      { path: "classrooms/:classroomId/meetings/new", element: staff(<MeetingFormPage />) },
      { path: "meetings/:meetingId/edit", element: staff(<MeetingFormPage />) },
      { path: "classrooms/:classroomId/assignments/new", element: staff(<AssignmentFormPage />) },
      { path: "assignments/:assignmentId/edit", element: staff(<AssignmentFormPage />) },
      { path: "classrooms/:classroomId/quizzes/new", element: staff(<QuizFormPage />) },
      { path: "quizzes/:quizId/edit", element: staff(<QuizFormPage />) },
      { path: "question-bank", element: staff(<QuestionBankPage />) },
      { path: "question-bank/:subjectId/new", element: staff(<QuestionFormPage />) },
      { path: "question-bank/:subjectId/import", element: staff(<QuestionImportPage />) },
      { path: "questions/:questionId/edit", element: staff(<QuestionFormPage />) },
      { path: "announcements/new", element: staff(<AnnouncementFormPage />) },
      { path: "announcements/manage", element: staff(<ManagedAnnouncementsPage />) },
      { path: "announcements/:announcementId/edit", element: staff(<AnnouncementFormPage />) },
      {
        path: "homeroom",
        element: (
          <RequireAuth roles={["teacher"]}>
            <HomeroomPage />
          </RequireAuth>
        ),
      },
      { path: "admin/academic", element: admin(<AcademicPage />) },
      { path: "admin/teaching", element: admin(<TeachingPage />) },
      { path: "admin/users", element: admin(<UsersPage />) },
      { path: "admin/users/:kind/:userId", element: admin(<UserPage />) },
      { path: "admin/imports/:kind", element: admin(<ImportPage />) },
      { path: "admin/reports", element: admin(<ReportsPage />) },
      { path: "admin/settings", element: admin(<SettingsPage />) },
      { path: "admin/settings/:group", element: admin(<SettingGroupPage />) },
      { path: "admin/system", element: admin(<SystemPage />) },
      { path: "admin/audit", element: admin(<AuditPage />) },
      { path: "meetings/:meetingId", element: <MeetingPage /> },
      { path: "assignments/:assignmentId", element: <AssignmentPage /> },
      { path: "quizzes/:quizId", element: <QuizPage /> },
      { path: "threads/:threadId", element: <ThreadPage /> },
      { path: "schedule", element: <SchedulePage /> },
      { path: "grades", element: <MyGradesPage /> },
      { path: "announcements", element: <AnnouncementsPage /> },
      { path: "announcements/:announcementId", element: <AnnouncementPage /> },
      { path: "notifications", element: <NotificationsPage /> },
      { path: "notifications/:notificationId", element: <NotificationRedirectPage /> },
      { path: "*", element: <NotFound /> },
    ],
  },
]);
