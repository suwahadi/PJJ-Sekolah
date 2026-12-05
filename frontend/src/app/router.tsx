import { lazy } from "react";
import { createBrowserRouter } from "react-router";

import ChangePasswordPage from "../features/auth/pages/change-password-page";
import ForgotPasswordPage from "../features/auth/pages/forgot-password-page";
import LoginPage from "../features/auth/pages/login-page";
import HomePage from "../features/home/pages/home-page";
import { RequireAuth } from "./guard";
import { NotFound } from "./not-found";
import { AppShell } from "./shell/app-shell";

const AccountPage = lazy(() => import("../features/account/pages/account-page"));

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
    path: "/",
    element: (
      <RequireAuth>
        <AppShell />
      </RequireAuth>
    ),
    children: [
      { index: true, element: <HomePage /> },
      { path: "account", element: <AccountPage /> },
      { path: "*", element: <NotFound /> },
    ],
  },
]);
