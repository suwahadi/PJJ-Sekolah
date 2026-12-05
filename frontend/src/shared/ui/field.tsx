import {
  type InputHTMLAttributes,
  type ReactNode,
  type SelectHTMLAttributes,
  type TextareaHTMLAttributes,
  useId,
} from "react";

import { cn } from "../lib/cn";

const control =
  "w-full rounded-xl border border-line-strong bg-white px-4 text-base text-ink placeholder:text-muted/80 " +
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
      <label htmlFor={id} className={hideLabel ? "sr-only" : "text-[15px] font-semibold text-soft"}>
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
      hintVisible={Boolean(keepHint)}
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
      hintVisible={Boolean(keepHint)}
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
  keepHint,
  hideLabel,
  error,
  wrapperClassName,
  className,
  children,
  ...rest
}: Common & SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <FieldShell
      label={label}
      hideLabel={hideLabel}
      hint={hint}
      hintVisible={Boolean(keepHint)}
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
    <label className={cn("flex min-h-11 cursor-pointer items-center gap-3 text-[15px]", className)}>
      <input type="checkbox" className="size-5 accent-[var(--brand-primary)]" {...rest} />
      <span>{label}</span>
    </label>
  );
}
