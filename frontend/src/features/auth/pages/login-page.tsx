import { type FormEvent, useState } from "react";
import { Link, Navigate } from "react-router";

import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { useLogin, useMe } from "../api/auth";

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

  return (
    <main>
      <h1>{t("auth.login_title")}</h1>
      <form onSubmit={submit} noValidate>
        <label htmlFor="identifier">{t("auth.identifier_label")}</label>
        <input
          id="identifier"
          name="identifier"
          inputMode="numeric"
          autoComplete="username"
          value={identifier}
          onChange={(e) => setIdentifier(e.target.value)}
          aria-describedby="identifier-hint"
          required
        />
        <p id="identifier-hint">{t("auth.identifier_hint")}</p>
        {fieldError(login.error, "identifier") && <p role="alert">{fieldError(login.error, "identifier")}</p>}
        <label htmlFor="password">{t("auth.password_label")}</label>
        <input
          id="password"
          name="password"
          type="password"
          autoComplete="current-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          required
        />
        {login.isError && <p role="alert">{errorMessage(login.error)}</p>}
        <button type="submit" disabled={login.isPending}>
          {login.isPending ? t("auth.logging_in") : t("auth.login_submit")}
        </button>
      </form>
      <Link to="/forgot-password">{t("auth.forgot_password")}</Link>
    </main>
  );
}
