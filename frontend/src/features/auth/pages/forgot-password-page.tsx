import { type FormEvent, useState } from "react";
import { Link, useSearchParams } from "react-router";

import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button, ButtonLink } from "../../../shared/ui/button";
import { TextField } from "../../../shared/ui/field";
import { Alert } from "../../../shared/ui/surface";
import { useConfirmReset, useRequestReset } from "../api/auth";
import { AuthLayout } from "../components/auth-layout";

export default function ForgotPasswordPage() {
  const [params] = useSearchParams();
  const token = params.get("token");
  return token ? <ConfirmReset token={token} /> : <RequestReset />;
}

function BackToLogin() {
  return (
    <Link
      to="/login"
      className="mt-5 inline-flex min-h-11 items-center font-semibold text-brand-text underline underline-offset-4"
    >
      {t("auth.back_to_login")}
    </Link>
  );
}

function RequestReset() {
  const reset = useRequestReset();
  const [identifier, setIdentifier] = useState("");
  const submit = (event: FormEvent) => {
    event.preventDefault();
    reset.mutate(identifier.trim());
  };
  return (
    <AuthLayout title={t("auth.reset_title")} intro={t("auth.reset_intro")}>
      {reset.isSuccess ? (
        <Alert tone="ok">{t("auth.reset_sent")}</Alert>
      ) : (
        <form onSubmit={submit} noValidate className="flex flex-col gap-4">
          <TextField
            label={t("auth.identifier_label")}
            autoComplete="username"
            autoCapitalize="none"
            value={identifier}
            onChange={(e) => setIdentifier(e.target.value)}
          />
          {reset.isError && <Alert tone="danger">{errorMessage(reset.error)}</Alert>}
          <Button
            type="submit"
            variant="primary"
            disabled={reset.isPending || !identifier.trim()}
            className="w-full"
          >
            {t("auth.reset_submit")}
          </Button>
        </form>
      )}
      <p className="mt-5 text-[15px] leading-relaxed text-soft">{t("auth.reset_ask_staff")}</p>
      <BackToLogin />
    </AuthLayout>
  );
}

function ConfirmReset({ token }: { token: string }) {
  const confirm = useConfirmReset();
  const [password, setPassword] = useState("");
  const submit = (event: FormEvent) => {
    event.preventDefault();
    confirm.mutate({ token, password });
  };
  const passwordError = fieldError(confirm.error, "password");
  return (
    <AuthLayout title={t("auth.reset_title")}>
      {confirm.isSuccess ? (
        <div className="flex flex-col gap-4">
          <Alert tone="ok">{t("auth.reset_done")}</Alert>
          <ButtonLink to="/login" variant="primary">
            {t("auth.login_submit")}
          </ButtonLink>
        </div>
      ) : (
        <form onSubmit={submit} noValidate className="flex flex-col gap-4">
          <TextField
            label={t("auth.new_password_label")}
            type="password"
            autoComplete="new-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            error={passwordError}
          />
          {confirm.isError && !passwordError && <Alert tone="danger">{errorMessage(confirm.error)}</Alert>}
          <Button type="submit" variant="primary" disabled={confirm.isPending} className="w-full">
            {t("auth.reset_confirm_submit")}
          </Button>
        </form>
      )}
      <BackToLogin />
    </AuthLayout>
  );
}
