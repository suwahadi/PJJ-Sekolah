import { type FormEvent, useState } from "react";
import { useNavigate } from "react-router";

import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { TextField } from "../../../shared/ui/field";
import { Alert } from "../../../shared/ui/surface";
import { useChangePassword, useMe } from "../api/auth";
import { AuthLayout } from "../components/auth-layout";

export function ChangePasswordForm({ onDone }: { onDone: () => void }) {
  const change = useChangePassword();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [confirm, setConfirm] = useState("");
  const mismatch = confirm.length > 0 && next !== confirm;
  const currentError = fieldError(change.error, "current_password");
  const nextError = fieldError(change.error, "new_password");

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (next !== confirm) {
      return;
    }
    change.mutate({ current_password: current, new_password: next }, { onSuccess: onDone });
  };

  return (
    <form onSubmit={submit} noValidate className="flex flex-col gap-4">
      <TextField
        label={t("auth.current_password_label")}
        type="password"
        autoComplete="current-password"
        value={current}
        onChange={(e) => setCurrent(e.target.value)}
        error={currentError}
      />
      <TextField
        label={t("auth.new_password_label")}
        type="password"
        autoComplete="new-password"
        value={next}
        onChange={(e) => setNext(e.target.value)}
        error={nextError}
      />
      <TextField
        label={t("auth.confirm_password_label")}
        type="password"
        autoComplete="new-password"
        value={confirm}
        onChange={(e) => setConfirm(e.target.value)}
        error={mismatch ? t("auth.passwords_mismatch") : undefined}
      />
      {change.isError && !currentError && !nextError && (
        <Alert tone="danger">{errorMessage(change.error)}</Alert>
      )}
      <Button
        type="submit"
        variant="primary"
        disabled={change.isPending || mismatch}
        className="w-full sm:w-auto"
      >
        {change.isPending ? t("auth.saving") : t("auth.change_password_submit")}
      </Button>
    </form>
  );
}

export default function ChangePasswordPage() {
  const navigate = useNavigate();
  const me = useMe();
  const forced = me.data?.user.must_change_password ?? false;
  return (
    <AuthLayout
      title={t("auth.change_password_title")}
      {...(forced ? { intro: t("auth.change_password_intro") } : {})}
    >
      <ChangePasswordForm onDone={() => void navigate("/", { replace: true })} />
    </AuthLayout>
  );
}
