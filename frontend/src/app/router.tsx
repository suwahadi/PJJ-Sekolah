import { lazy } from "react";
import { createBrowserRouter } from "react-router";

import ChangePasswordPage from "../features/auth/pages/change-password-page";
import ForgotPasswordPage from "../features/auth/pages/forgot-password-page";
import LoginPage from "../features/auth/pages/login-page";
import HomePage from "../features/home/pages/home-page";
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
const NotificationRedirectPage = lazy(
  () => import("../features/notification/pages/notification-redirect-page"),
);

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
        ],
      },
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
