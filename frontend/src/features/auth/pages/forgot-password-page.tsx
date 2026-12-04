import { type FormEvent, useState } from "react";
import { useSearchParams } from "react-router";

import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { useConfirmReset, useRequestReset } from "../api/auth";

export default function ForgotPasswordPage() {
  const [params] = useSearchParams();
  const token = params.get("token");
  return token ? <ConfirmReset token={token} /> : <RequestReset />;
}

function RequestReset() {
  const reset = useRequestReset();
  const [identifier, setIdentifier] = useState("");
  const submit = (event: FormEvent) => {
    event.preventDefault();
    reset.mutate(identifier.trim());
  };
  return (
    <main>
      <h1>{t("auth.reset_title")}</h1>
      <p>{t("auth.reset_intro")}</p>
      {reset.isSuccess ? (
        <p role="status">{t("auth.reset_sent")}</p>
      ) : (
        <form onSubmit={submit}>
          <label htmlFor="identifier">{t("auth.identifier_label")}</label>
          <input id="identifier" value={identifier} onChange={(e) => setIdentifier(e.target.value)} />
          {reset.isError && <p role="alert">{errorMessage(reset.error)}</p>}
          <button type="submit" disabled={reset.isPending}>
            {t("auth.reset_submit")}
          </button>
        </form>
      )}
      <p>{t("auth.reset_ask_staff")}</p>
    </main>
  );
}

function ConfirmReset({ token }: { token: string }) {
  const confirm = useConfirmReset();
  const [password, setPassword] = useState("");
  const submit = (event: FormEvent) => {
    event.preventDefault();
    confirm.mutate({ token, password });
  };
  return (
    <main>
      <h1>{t("auth.reset_title")}</h1>
      {confirm.isSuccess ? (
        <p role="status">{t("auth.reset_done")}</p>
      ) : (
        <form onSubmit={submit}>
          <label htmlFor="password">{t("auth.new_password_label")}</label>
          <input
            id="password"
            type="password"
            autoComplete="new-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          {fieldError(confirm.error, "password") && (
            <p role="alert">{fieldError(confirm.error, "password")}</p>
          )}
          {confirm.isError && !fieldError(confirm.error, "password") && (
            <p role="alert">{errorMessage(confirm.error)}</p>
          )}
          <button type="submit" disabled={confirm.isPending}>
            {t("auth.reset_confirm_submit")}
          </button>
        </form>
      )}
    </main>
  );
}
