import type { UseMutationResult } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { ConfirmDialog, Dialog } from "../../../shared/ui/layout";

export interface PasswordTarget {
  id: string;
  full_name: string;
}

export function TemporaryPasswordDialog({
  value,
  onClose,
}: {
  value: { name: string; password: string } | null;
  onClose: () => void;
}) {
  return (
    <Dialog open={value !== null} title={t("homeroom.temporary_title")} onClose={onClose}>
      <div className="flex flex-col gap-3">
        <p className="text-[15px]">{t("homeroom.temporary_body", { name: value?.name ?? "" })}</p>
        <p className="rounded-xl bg-accent-soft px-4 py-3 text-center font-mono text-2xl font-bold tracking-widest break-all">
          {value?.password}
        </p>
      </div>
    </Dialog>
  );
}

export function ResetPasswordFlow({
  target,
  onClose,
  reset,
}: {
  target: PasswordTarget | null;
  onClose: () => void;
  reset: UseMutationResult<{ temporary_password: string }, Error, string>;
}) {
  const [temporary, setTemporary] = useState<{ name: string; password: string } | null>(null);
  const close = () => {
    reset.reset();
    onClose();
  };
  return (
    <>
      <ConfirmDialog
        open={target !== null}
        title={t("homeroom.reset_password")}
        message={
          reset.isError
            ? errorMessage(reset.error)
            : t("homeroom.reset_confirm", { name: target?.full_name ?? "" })
        }
        confirmLabel={t("homeroom.reset_password")}
        pending={reset.isPending}
        error={reset.error}
        onConfirm={() =>
          target &&
          reset.mutate(target.id, {
            onSuccess: (result) => {
              setTemporary({ name: target.full_name, password: result.temporary_password });
              close();
            },
          })
        }
        onClose={close}
      />
      <TemporaryPasswordDialog value={temporary} onClose={() => setTemporary(null)} />
    </>
  );
}
