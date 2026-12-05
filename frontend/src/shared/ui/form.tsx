import { type FormEvent, type ReactNode, useState } from "react";

import { errorMessage } from "../lib/errors";
import { fromDateTimeInput, toDateTimeInput } from "../lib/format";
import { t } from "../lib/i18n";
import { Button } from "./button";
import { TextField } from "./field";
import { ConfirmDialog } from "./layout";
import { Alert, Card } from "./surface";

export function FormCard({
  onSubmit,
  error,
  pending,
  submitLabel,
  onCancel,
  children,
}: {
  onSubmit: () => void;
  error: unknown;
  pending: boolean;
  submitLabel: string;
  onCancel: () => void;
  children: ReactNode;
}) {
  const [dirty, setDirty] = useState(false);
  const [discarding, setDiscarding] = useState(false);
  const submit = (event: FormEvent) => {
    event.preventDefault();
    onSubmit();
  };
  const cancel = () => (dirty ? setDiscarding(true) : onCancel());
  return (
    <Card className="p-5 md:p-7">
      <form onSubmit={submit} onChange={() => setDirty(true)} className="flex flex-col gap-5" noValidate>
        {children}
        {Boolean(error) && <Alert tone="danger">{errorMessage(error)}</Alert>}
        <div className="flex gap-2.5 border-t border-line pt-5 [&>*]:min-w-0 [&>*]:flex-1">
          <Button type="button" onClick={cancel}>
            {t("ui.cancel")}
          </Button>
          <Button type="submit" variant="primary" disabled={pending}>
            {pending ? t("ui.saving") : submitLabel}
          </Button>
        </div>
      </form>
      <ConfirmDialog
        open={discarding}
        title={t("ui.discard_title")}
        message={t("ui.discard_body")}
        confirmLabel={t("ui.discard")}
        danger
        onConfirm={onCancel}
        onClose={() => setDiscarding(false)}
      />
    </Card>
  );
}

export function FormSection({ title, children }: { title: string; children: ReactNode }) {
  return (
    <fieldset className="flex flex-col gap-4 border-t border-line pt-5 first:border-t-0 first:pt-0">
      <legend className="mb-1 text-[17px] font-extrabold text-brand-text">{title}</legend>
      {children}
    </fieldset>
  );
}

export function DateTimeField({
  label,
  value,
  onChange,
  error,
  hint,
  required,
}: {
  label: string;
  value: string;
  onChange: (iso: string) => void;
  error?: string | undefined;
  hint?: string | undefined;
  required?: boolean;
}) {
  return (
    <TextField
      type="datetime-local"
      label={label}
      value={toDateTimeInput(value)}
      onChange={(event) => onChange(fromDateTimeInput(event.target.value))}
      error={error}
      hint={hint}
      required={required}
    />
  );
}

export function numberOrUndefined(value: string): number | undefined {
  if (value.trim() === "") {
    return undefined;
  }
  const parsed = Number(value.replace(",", "."));
  return Number.isFinite(parsed) ? parsed : undefined;
}

export function splitList(value: string): string[] {
  return value
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
}
