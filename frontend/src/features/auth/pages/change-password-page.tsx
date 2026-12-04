import { type FormEvent, useState } from "react";
import { useNavigate } from "react-router";

import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { useChangePassword } from "../api/auth";

export default function ChangePasswordPage() {
  const change = useChangePassword();
  const navigate = useNavigate();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [confirm, setConfirm] = useState("");
  const mismatch = confirm.length > 0 && next !== confirm;

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (next !== confirm) {
      return;
    }
    change.mutate(
      { current_password: current, new_password: next },
      { onSuccess: () => void navigate("/", { replace: true }) },
    );
  };

  return (
    <main>
      <h1>{t("auth.change_password_title")}</h1>
      <p>{t("auth.change_password_intro")}</p>
      <form onSubmit={submit} noValidate>
        <label htmlFor="current">{t("auth.current_password_label")}</label>
        <input
          id="current"
          type="password"
          autoComplete="current-password"
          value={current}
          onChange={(e) => setCurrent(e.target.value)}
        />
        {fieldError(change.error, "current_password") && (
          <p role="alert">{fieldError(change.error, "current_password")}</p>
        )}
        <label htmlFor="next">{t("auth.new_password_label")}</label>
        <input
          id="next"
          type="password"
          autoComplete="new-password"
          value={next}
          onChange={(e) => setNext(e.target.value)}
        />
        {fieldError(change.error, "new_password") && (
          <p role="alert">{fieldError(change.error, "new_password")}</p>
        )}
        <label htmlFor="confirm">{t("auth.confirm_password_label")}</label>
        <input
          id="confirm"
          type="password"
          autoComplete="new-password"
          value={confirm}
          onChange={(e) => setConfirm(e.target.value)}
        />
        {mismatch && <p role="alert">{t("auth.passwords_mismatch")}</p>}
        {change.isError && !fieldError(change.error, "new_password") && (
          <p role="alert">{errorMessage(change.error)}</p>
        )}
        <button type="submit" disabled={change.isPending || mismatch}>
          {change.isPending ? t("auth.saving") : t("auth.change_password_submit")}
        </button>
      </form>
    </main>
  );
}
