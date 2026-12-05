import { type FormEvent, useState } from "react";
import { Link, Navigate } from "react-router";

import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { TextField } from "../../../shared/ui/field";
import { Alert } from "../../../shared/ui/surface";
import { useLogin, useMe } from "../api/auth";
import { AuthLayout } from "../components/auth-layout";

export default function LoginPage() {
  const me = useMe();
  const login = useLogin();
  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");

  if (me.data) {
    return <Navigate to="/" replace />;
  }

  const submit = (event: FormEvent) => {
    event.preventDefault();
    login.mutate({ identifier: identifier.trim(), password });
  };
  const identifierError = fieldError(login.error, "identifier");
  const passwordError = fieldError(login.error, "password");

  return (
    <AuthLayout title={t("auth.login_title")} intro={t("auth.login_intro")}>
      <form onSubmit={submit} noValidate className="flex flex-col gap-4">
        <TextField
          label={t("auth.identifier_label")}
          name="identifier"
          autoComplete="username"
          autoCapitalize="none"
          value={identifier}
          onChange={(e) => setIdentifier(e.target.value)}
          hint={t("auth.identifier_hint")}
          error={identifierError}
          required
        />
        <TextField
          label={t("auth.password_label")}
          name="password"
          type="password"
          autoComplete="current-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          error={passwordError}
          required
        />
        {login.isError && !identifierError && !passwordError && (
          <Alert tone="danger">{errorMessage(login.error)}</Alert>
        )}
        <Button type="submit" variant="primary" disabled={login.isPending} className="mt-1 w-full">
          {login.isPending ? t("auth.logging_in") : t("auth.login_submit")}
        </Button>
      </form>
      <Link
        to="/forgot-password"
        className="mt-5 inline-flex min-h-11 items-center font-semibold text-brand-text underline underline-offset-4"
      >
        {t("auth.forgot_password")}
      </Link>
    </AuthLayout>
  );
}
