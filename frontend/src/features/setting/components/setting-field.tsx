import { useState } from "react";

import type { SettingItem, Weights } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { t, tOr } from "../../../shared/lib/i18n";
import { Button, buttonClass } from "../../../shared/ui/button";
import { CheckboxField, SelectField, TextField } from "../../../shared/ui/field";
import { Icon } from "../../../shared/ui/icon";
import { Alert } from "../../../shared/ui/surface";
import { downloadUrl, useUpload } from "../../upload/api/upload";

export function settingLabel(key: string): string {
  return tOr(`setting.${key}`, key);
}

const LONG_TEXT = 200;

export function settingSpan(item: SettingItem): string {
  if (item.kind === "list" || item.kind === "weights" || item.kind === "file") {
    return "sm:col-span-2 xl:col-span-3";
  }
  if (item.kind === "string" && (item.max_length ?? 0) >= LONG_TEXT) {
    return "sm:col-span-2";
  }
  return "";
}

export function optionLabel(value: string): string {
  return tOr(`setting.option.${value}`, value.toUpperCase());
}

function hintFor(item: SettingItem): string | undefined {
  const hint = tOr(`setting.${item.key}.hint`, "");
  const range =
    item.kind === "int" && item.min !== undefined && item.max !== undefined
      ? t("setting.range", { min: item.min, max: item.max })
      : "";
  return [hint, range].filter(Boolean).join(" ") || undefined;
}

function FileSetting({
  item,
  value,
  onChange,
  error,
}: {
  item: SettingItem;
  value: string;
  onChange: (value: string) => void;
  error: string | undefined;
}) {
  const upload = useUpload("branding");
  return (
    <div className="flex flex-col gap-2">
      <span className="text-base font-semibold text-soft">{settingLabel(item.key)}</span>
      <div className="flex flex-wrap items-center gap-3">
        {value ? (
          <img
            src={downloadUrl(value, true)}
            alt=""
            className="size-16 rounded-xl border border-line bg-subtle object-contain"
          />
        ) : (
          <span className="grid size-16 place-items-center rounded-xl border border-dashed border-line-strong text-muted">
            <Icon name="file" />
          </span>
        )}
        <label className={buttonClass("secondary", "sm", "cursor-pointer")}>
          <Icon name="upload" />
          {upload.isPending ? t("setting.uploading") : t("setting.choose_image")}
          <input
            type="file"
            accept="image/png,image/jpeg,image/webp"
            className="sr-only"
            disabled={upload.isPending}
            onChange={(event) => {
              const file = event.target.files?.[0];
              event.target.value = "";
              if (file) {
                upload.mutate(file, { onSuccess: (saved) => onChange(saved.id) });
              }
            }}
          />
        </label>
        {value && (
          <Button size="sm" variant="ghost" icon="trash" onClick={() => onChange("")}>
            {t("setting.remove_image")}
          </Button>
        )}
      </div>
      {hintFor(item) && <p className="text-sm text-muted">{hintFor(item)}</p>}
      {upload.isError && <Alert tone="danger">{errorMessage(upload.error)}</Alert>}
      {error && <p className="text-sm font-semibold text-danger">{error}</p>}
    </div>
  );
}

function WeightsSetting({
  item,
  value,
  onChange,
  error,
}: {
  item: SettingItem;
  value: Weights;
  onChange: (value: Weights) => void;
  error: string | undefined;
}) {
  const total = value.assignment + value.quiz + value.attendance;
  const field = (key: keyof Weights, label: string) => (
    <TextField
      type="number"
      inputMode="numeric"
      min={0}
      max={100}
      label={label}
      value={value[key]}
      onChange={(event) => onChange({ ...value, [key]: Number(event.target.value) || 0 })}
    />
  );
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-1 text-base font-semibold text-soft">{settingLabel(item.key)}</legend>
      <div className="grid grid-cols-3 gap-3">
        {field("assignment", t("grade.assignments"))}
        {field("quiz", t("grade.quizzes"))}
        {field("attendance", t("grade.attendance"))}
      </div>
      <p className={total === 100 ? "text-sm text-muted" : "text-sm font-semibold text-danger"}>
        {t("grade.weights_total", { total })}
      </p>
      {error && <p className="text-sm font-semibold text-danger">{error}</p>}
    </fieldset>
  );
}

function SecretSetting({
  item,
  value,
  onChange,
  error,
}: {
  item: SettingItem;
  value: string;
  onChange: (value: string) => void;
  error: string | undefined;
}) {
  const [show, setShow] = useState(false);
  return (
    <div className="flex items-end gap-2">
      <TextField
        type={show ? "text" : "password"}
        autoComplete="off"
        label={settingLabel(item.key)}
        placeholder={item.is_set ? t("setting.secret_set") : t("setting.secret_unset")}
        value={value}
        disabled={item.read_only}
        onChange={(event) => onChange(event.target.value)}
        error={error}
        wrapperClassName="flex-1"
      />
      {!item.read_only && (
        <Button
          variant="ghost"
          className={error ? "mb-7 size-12 px-0" : "size-12 px-0"}
          aria-label={show ? t("setting.hide_secret") : t("setting.show_secret")}
          onClick={() => setShow(!show)}
        >
          <Icon name="eye" />
        </Button>
      )}
    </div>
  );
}

export function SettingField({
  item,
  value,
  onChange,
  error,
}: {
  item: SettingItem;
  value: unknown;
  onChange: (value: unknown) => void;
  error: string | undefined;
}) {
  const label = settingLabel(item.key);
  const hint = hintFor(item);
  switch (item.kind) {
    case "bool":
      return (
        <div className="flex flex-col gap-1">
          <CheckboxField
            label={label}
            checked={value === true}
            disabled={item.read_only}
            onChange={(event) => onChange(event.target.checked)}
          />
          {hint && <p className="pl-8 text-sm text-muted">{hint}</p>}
          {error && <p className="pl-8 text-sm font-semibold text-danger">{error}</p>}
        </div>
      );
    case "int":
      return (
        <TextField
          type="number"
          inputMode="numeric"
          label={label}
          hint={hint}
          keepHint
          min={item.min}
          max={item.max}
          value={typeof value === "number" ? value : ""}
          disabled={item.read_only}
          onChange={(event) => onChange(event.target.value === "" ? "" : Number(event.target.value))}
          error={error}
        />
      );
    case "enum":
      return (
        <SelectField
          label={label}
          hint={hint}
          value={typeof value === "string" ? value : ""}
          disabled={item.read_only}
          onChange={(event) => onChange(event.target.value)}
          error={error}
        >
          {(item.options ?? []).map((option) => (
            <option key={option} value={option}>
              {optionLabel(option)}
            </option>
          ))}
        </SelectField>
      );
    case "list": {
      const selected = Array.isArray(value) ? (value as string[]) : [];
      return (
        <fieldset className="flex flex-col gap-1">
          <legend className="mb-1 text-base font-semibold text-soft">{label}</legend>
          <div className="grid grid-cols-2 gap-x-4 sm:grid-cols-3">
            {(item.options ?? []).map((option) => (
              <CheckboxField
                key={option}
                label={optionLabel(option)}
                checked={selected.includes(option)}
                disabled={item.read_only}
                onChange={(event) =>
                  onChange(
                    event.target.checked
                      ? [...selected, option]
                      : selected.filter((entry) => entry !== option),
                  )
                }
              />
            ))}
          </div>
          {hint && <p className="text-sm text-muted">{hint}</p>}
          {error && <p className="text-sm font-semibold text-danger">{error}</p>}
        </fieldset>
      );
    }
    case "weights":
      return (
        <WeightsSetting
          item={item}
          value={(value as Weights | null) ?? { assignment: 0, quiz: 0, attendance: 0 }}
          onChange={onChange}
          error={error}
        />
      );
    case "secret":
      return (
        <SecretSetting
          item={item}
          value={typeof value === "string" ? value : ""}
          onChange={onChange}
          error={error}
        />
      );
    case "file":
      return (
        <FileSetting
          item={item}
          value={typeof value === "string" ? value : ""}
          onChange={onChange}
          error={error}
        />
      );
    case "string":
      return (
        <TextField
          type={
            item.key === "branding.primary_color" ? "color" : item.key === "backup.time" ? "time" : "text"
          }
          label={label}
          hint={hint}
          keepHint
          {...(item.max_length ? { maxLength: item.max_length } : {})}
          value={typeof value === "string" ? value : ""}
          disabled={item.read_only}
          onChange={(event) => onChange(event.target.value)}
          error={error}
          {...(item.key === "branding.primary_color" ? { className: "h-12 p-1" } : {})}
          {...(item.read_only
            ? {}
            : item.key === "branding.primary_color"
              ? { wrapperClassName: "w-28" }
              : {})}
        />
      );
  }
}
