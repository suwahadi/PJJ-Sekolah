import {
  type InputHTMLAttributes,
  type ReactNode,
  type SelectHTMLAttributes,
  type TextareaHTMLAttributes,
  useId,
  useState,
} from "react";

import { cn } from "../lib/cn";
import { t } from "../lib/i18n";
import { Icon } from "./icon";

const control =
  "w-full rounded-xl border border-field bg-white px-4 text-base text-ink placeholder:text-muted " +
  "focus:border-brand focus:outline-none focus-visible:outline-3 focus-visible:outline-accent " +
  "disabled:bg-subtle aria-invalid:border-danger";

interface FieldShellProps {
  label: string;
  hint?: string | undefined;
  hintVisible?: boolean;
  hideLabel?: boolean | undefined;
  error?: string | undefined;
  children: (ids: { id: string; describedBy: string | undefined; invalid: boolean }) => ReactNode;
  className?: string;
}

function FieldShell({
  label,
  hint,
  hintVisible = true,
  hideLabel,
  error,
  children,
  className,
}: FieldShellProps) {
  const id = useId();
  const hintId = hint ? `${id}-hint` : undefined;
  const errorId = error ? `${id}-error` : undefined;
  const describedBy = [hintId, errorId].filter(Boolean).join(" ") || undefined;
  return (
    <div className={cn("flex flex-col gap-1.5", className)}>
      <label htmlFor={id} className={hideLabel ? "sr-only" : "text-base font-semibold text-soft"}>
        {label}
      </label>
      {children({ id, describedBy, invalid: Boolean(error) })}
      {hint && (
        <p id={hintId} className={hintVisible ? "text-sm text-muted" : "sr-only"}>
          {hint}
        </p>
      )}
      {error && (
        <p id={errorId} className="text-sm font-semibold text-danger">
          {error}
        </p>
      )}
    </div>
  );
}

type Common = {
  label: string;
  hint?: string | undefined;
  keepHint?: boolean;
  hideLabel?: boolean;
  error?: string | undefined;
  wrapperClassName?: string;
};

const placeholderTypes = new Set(["text", "email", "number", "url", "search", "tel", "password"]);

export function TextField({
  label,
  hint,
  keepHint,
  hideLabel,
  error,
  wrapperClassName,
  className,
  placeholder,
  ...rest
}: Common & InputHTMLAttributes<HTMLInputElement>) {
  const hintAsPlaceholder = !keepHint && placeholderTypes.has(rest.type ?? "text") && !placeholder;
  return (
    <FieldShell
      label={label}
      hideLabel={hideLabel}
      hint={hint}
      hintVisible={!hintAsPlaceholder}
      error={error}
      {...(wrapperClassName ? { className: wrapperClassName } : {})}
    >
      {({ id, describedBy, invalid }) => (
        <input
          id={id}
          aria-describedby={describedBy}
          aria-invalid={invalid || undefined}
          className={cn(control, "min-h-12", className)}
          placeholder={hintAsPlaceholder ? hint : placeholder}
          {...rest}
        />
      )}
    </FieldShell>
  );
}

export function PasswordField({
  label,
  hint,
  hideLabel,
  error,
  wrapperClassName,
  className,
  placeholder,
  disabled,
  ...rest
}: Common & Omit<InputHTMLAttributes<HTMLInputElement>, "type">) {
  const [visible, setVisible] = useState(false);
  return (
    <FieldShell
      label={label}
      hideLabel={hideLabel}
      hint={hint}
      hintVisible={Boolean(placeholder)}
      error={error}
      {...(wrapperClassName ? { className: wrapperClassName } : {})}
    >
      {({ id, describedBy, invalid }) => (
        <div className="relative">
          <input
            id={id}
            type={visible ? "text" : "password"}
            aria-describedby={describedBy}
            aria-invalid={invalid || undefined}
            className={cn(control, "min-h-12 pr-14", className)}
            placeholder={placeholder ?? hint}
            disabled={disabled}
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            {...rest}
          />
          {!disabled && (
            <button
              type="button"
              aria-label={visible ? t("ui.hide_password") : t("ui.show_password")}
              aria-pressed={visible}
              aria-controls={id}
              onClick={() => setVisible(!visible)}
              className="absolute inset-y-0 right-0 grid w-12 cursor-pointer place-items-center rounded-r-xl text-muted hover:text-brand-text focus-visible:outline-3 focus-visible:outline-accent"
            >
              <Icon name={visible ? "eyeOff" : "eye"} />
            </button>
          )}
        </div>
      )}
    </FieldShell>
  );
}

export function TextAreaField({
  label,
  hint,
  keepHint,
  hideLabel,
  error,
  wrapperClassName,
  className,
  placeholder,
  ...rest
}: Common & TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return (
    <FieldShell
      label={label}
      hideLabel={hideLabel}
      hint={hint}
      hintVisible={Boolean(keepHint || placeholder)}
      error={error}
      {...(wrapperClassName ? { className: wrapperClassName } : {})}
    >
      {({ id, describedBy, invalid }) => (
        <textarea
          id={id}
          aria-describedby={describedBy}
          aria-invalid={invalid || undefined}
          className={cn(control, "min-h-28 py-3 leading-relaxed", className)}
          placeholder={placeholder ?? (keepHint ? undefined : hint)}
          {...rest}
        />
      )}
    </FieldShell>
  );
}

export function SelectField({
  label,
  hint,
  hideLabel,
  error,
  wrapperClassName,
  className,
  children,
  ...rest
}: Omit<Common, "keepHint"> & SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <FieldShell
      label={label}
      hideLabel={hideLabel}
      hint={hint}
      hintVisible
      error={error}
      {...(wrapperClassName ? { className: wrapperClassName } : {})}
    >
      {({ id, describedBy, invalid }) => (
        <select
          id={id}
          aria-describedby={describedBy}
          aria-invalid={invalid || undefined}
          className={cn(control, "min-h-12 pr-10", className)}
          {...rest}
        >
          {children}
        </select>
      )}
    </FieldShell>
  );
}

export function CheckboxField({
  label,
  className,
  ...rest
}: { label: string } & InputHTMLAttributes<HTMLInputElement>) {
  return (
    <label className={cn("flex min-h-11 cursor-pointer items-center gap-3 text-base", className)}>
      <input type="checkbox" className="size-5 accent-[var(--brand-primary)]" {...rest} />
      <span>{label}</span>
    </label>
  );
}
