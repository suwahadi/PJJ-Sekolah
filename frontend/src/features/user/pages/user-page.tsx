import { useState } from "react";
import { useNavigate, useParams } from "react-router";

import type { Account, Gender } from "../../../shared/api/types";
import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { Loading, QueryView } from "../../../shared/ui/feedback";
import { SelectField, TextField } from "../../../shared/ui/field";
import { FormCard } from "../../../shared/ui/form";
import { ConfirmDialog, Dialog, PageHeader } from "../../../shared/ui/layout";
import { Alert, Badge, Card, CardTitle } from "../../../shared/ui/surface";
import { useAdminClasses } from "../../academic/api/academic";
import {
  type AccountKind,
  useAccount,
  useAdminResetPassword,
  useLogoutEverywhere,
  useMoveStudent,
  useSaveAccount,
  useSetAccountStatus,
} from "../api/users";
import { ResetPasswordFlow, TemporaryPasswordDialog } from "../components/password-dialogs";

function AccountForm({
  kind,
  account,
  onSaved,
}: {
  kind: AccountKind;
  account: Account | null;
  onSaved: (saved: { user: Account; initial_password?: string }) => void;
}) {
  const navigate = useNavigate();
  const save = useSaveAccount(kind);
  const classes = useAdminClasses();
  const [identifier, setIdentifier] = useState((kind === "teachers" ? account?.nip : account?.nisn) ?? "");
  const [fullName, setFullName] = useState(account?.full_name ?? "");
  const [gender, setGender] = useState<Gender | "">(account?.gender ?? "");
  const [email, setEmail] = useState(account?.email ?? "");
  const [phone, setPhone] = useState(account?.phone ?? "");
  const [classId, setClassId] = useState(account?.class_id ?? "");
  const [saved, setSaved] = useState(false);
  const identifierField = kind === "teachers" ? "nip" : "nisn";
  const submit = () => {
    const common = {
      full_name: fullName.trim(),
      gender: gender as Gender,
      ...(email.trim() ? { email: email.trim() } : {}),
      ...(phone.trim() ? { phone: phone.trim() } : {}),
    };
    const body =
      kind === "teachers"
        ? { ...common, nip: identifier.trim() }
        : { ...common, nisn: identifier.trim(), class_id: classId || null };
    save.mutate(
      { id: account?.id, body },
      {
        onSuccess: (result) => {
          setSaved(true);
          onSaved(result);
        },
      },
    );
  };
  return (
    <FormCard
      onSubmit={submit}
      error={save.error}
      pending={save.isPending}
      submitLabel={account ? t("ui.save") : t("users.create")}
      onCancel={() => void navigate(`/admin/users?tab=${kind}`)}
    >
      {saved && account && <Alert tone="ok">{t("users.saved")}</Alert>}
      <div className="@container">
        <div className="grid items-start gap-4 @lg:grid-cols-2 @3xl:grid-cols-3">
          <TextField
            label={kind === "teachers" ? t("users.nip") : t("users.nisn")}
            hint={kind === "teachers" ? t("users.nip_hint") : t("users.nisn_hint")}
            value={identifier}
            inputMode={kind === "students" ? "numeric" : undefined}
            onChange={(event) => setIdentifier(event.target.value)}
            error={fieldError(save.error, identifierField)}
            required
          />
          <TextField
            label={t("users.full_name")}
            value={fullName}
            onChange={(event) => setFullName(event.target.value)}
            error={fieldError(save.error, "full_name")}
            required
          />
          <SelectField
            label={t("users.gender")}
            value={gender}
            onChange={(event) => setGender(event.target.value as Gender | "")}
            error={fieldError(save.error, "gender")}
            required
          >
            <option value="" disabled>
              {t("users.gender_choose")}
            </option>
            <option value="male">{t("users.gender_male")}</option>
            <option value="female">{t("users.gender_female")}</option>
          </SelectField>
          <TextField
            type="email"
            label={t("users.email")}
            hint={t("users.email_hint")}
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            error={fieldError(save.error, "email")}
          />
          <TextField
            type="tel"
            inputMode="numeric"
            autoComplete="tel"
            label={t("users.phone")}
            hint={t("users.phone_hint")}
            value={phone}
            onChange={(event) => setPhone(event.target.value)}
            error={fieldError(save.error, "phone")}
          />
          {kind === "students" && !account && (
            <SelectField
              label={t("teaching.class")}
              value={classId}
              onChange={(event) => setClassId(event.target.value)}
              error={fieldError(save.error, "class_id")}
            >
              <option value="">{t("users.no_class")}</option>
              {(classes.data ?? []).map((option) => (
                <option key={option.id} value={option.id}>
                  {option.name}
                </option>
              ))}
            </SelectField>
          )}
        </div>
      </div>
    </FormCard>
  );
}

function MoveClassDialog({ account, onClose }: { account: Account; onClose: () => void }) {
  const classes = useAdminClasses();
  const move = useMoveStudent();
  const [classId, setClassId] = useState(account.class_id ?? "");
  return (
    <Dialog
      open
      title={t("users.move_class")}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t("ui.cancel")}</Button>
          <Button
            variant="primary"
            disabled={!classId || move.isPending}
            onClick={() => move.mutate({ id: account.id, classId }, { onSuccess: onClose })}
          >
            {t("ui.save")}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <SelectField
          label={t("teaching.class")}
          value={classId}
          onChange={(event) => setClassId(event.target.value)}
        >
          <option value="">{t("teaching.choose")}</option>
          {(classes.data ?? []).map((option) => (
            <option key={option.id} value={option.id}>
              {option.name}
            </option>
          ))}
        </SelectField>
        {move.isError && <Alert tone="danger">{errorMessage(move.error)}</Alert>}
      </div>
    </Dialog>
  );
}

function AccountActions({ kind, account }: { kind: AccountKind; account: Account }) {
  const status = useSetAccountStatus(kind);
  const reset = useAdminResetPassword();
  const logout = useLogoutEverywhere();
  const [dialog, setDialog] = useState<"status" | "reset" | "logout" | "move" | null>(null);
  const close = () => {
    status.reset();
    logout.reset();
    setDialog(null);
  };
  return (
    <Card className="flex flex-col gap-4 p-5">
      <CardTitle icon="settings">{t("users.actions")}</CardTitle>
      <dl className="grid gap-2 text-base">
        <div className="flex justify-between gap-3">
          <dt className="text-muted">{t("users.status")}</dt>
          <dd>
            <Badge tone={account.is_active ? "ok" : "neutral"}>
              {account.is_active ? t("users.status_active") : t("users.status_inactive")}
            </Badge>
          </dd>
        </div>
        <div className="flex justify-between gap-3">
          <dt className="text-muted">{t("users.last_login")}</dt>
          <dd className="text-right font-semibold">
            {account.last_login_at ? formatDateTime(account.last_login_at) : t("member.never_login")}
          </dd>
        </div>
        {kind === "students" && (
          <div className="flex justify-between gap-3">
            <dt className="text-muted">{t("teaching.class")}</dt>
            <dd className="font-semibold">{account.class_name ?? t("users.no_class")}</dd>
          </div>
        )}
      </dl>
      {logout.isSuccess && <Alert tone="ok">{t("users.logout_done")}</Alert>}
      <div className="flex flex-col gap-2">
        {kind === "students" && (
          <Button icon="users" onClick={() => setDialog("move")}>
            {t("users.move_class")}
          </Button>
        )}
        <Button icon="key" onClick={() => setDialog("reset")}>
          {t("homeroom.reset_password")}
        </Button>
        <Button icon="logout" onClick={() => setDialog("logout")}>
          {t("users.logout_all")}
        </Button>
        <Button
          variant={account.is_active ? "danger" : "primary"}
          icon={account.is_active ? "lock" : "unlock"}
          onClick={() => setDialog("status")}
        >
          {account.is_active ? t("users.deactivate") : t("users.activate")}
        </Button>
      </div>
      {dialog === "move" && <MoveClassDialog account={account} onClose={close} />}
      <ResetPasswordFlow target={dialog === "reset" ? account : null} onClose={close} reset={reset} />
      <ConfirmDialog
        open={dialog === "logout"}
        title={t("users.logout_all")}
        message={t("users.logout_body", { name: account.full_name })}
        confirmLabel={t("users.logout_all_confirm")}
        pending={logout.isPending}
        error={logout.error}
        onConfirm={() => logout.mutate(account.id, { onSuccess: () => setDialog(null) })}
        onClose={close}
      />
      <ConfirmDialog
        open={dialog === "status"}
        danger={account.is_active}
        title={account.is_active ? t("users.deactivate") : t("users.activate")}
        message={
          status.isError
            ? errorMessage(status.error)
            : account.is_active
              ? t("users.deactivate_body", { name: account.full_name })
              : t("users.activate_body", { name: account.full_name })
        }
        confirmLabel={account.is_active ? t("users.deactivate") : t("users.activate")}
        pending={status.isPending}
        error={status.error}
        onConfirm={() => status.mutate({ id: account.id, active: !account.is_active }, { onSuccess: close })}
        onClose={close}
      />
    </Card>
  );
}

function header(kind: AccountKind, title: string) {
  return (
    <PageHeader
      crumbs={[
        { label: t("nav.users"), to: `/admin/users?tab=${kind}` },
        { label: kind === "teachers" ? t("users.teachers") : t("users.students") },
      ]}
      title={title}
    />
  );
}

export default function UserPage() {
  const navigate = useNavigate();
  const { kind: kindParam, userId = "" } = useParams();
  const kind: AccountKind = kindParam === "teachers" ? "teachers" : "students";
  const creating = userId === "new";
  const account = useAccount(kind, creating ? "" : userId);
  const [created, setCreated] = useState<{ name: string; password: string; id: string } | null>(null);

  if (creating) {
    return (
      <div className="flex flex-col gap-6">
        {header(kind, kind === "teachers" ? t("users.add_teacher") : t("users.add_student"))}
        <AccountForm
          kind={kind}
          account={null}
          onSaved={(saved) =>
            setCreated({
              name: saved.user.full_name,
              password: saved.initial_password ?? "",
              id: saved.user.id,
            })
          }
        />
        <TemporaryPasswordDialog
          value={created}
          onClose={() => created && void navigate(`/admin/users/${kind}/${created.id}`, { replace: true })}
        />
      </div>
    );
  }
  if (account.isPending) {
    return <Loading />;
  }
  return (
    <QueryView query={account}>
      {(data) => (
        <div className="flex flex-col gap-6">
          {header(kind, data.full_name)}
          <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
            <AccountForm key={data.id} kind={kind} account={data} onSaved={() => undefined} />
            <AccountActions kind={kind} account={data} />
          </div>
        </div>
      )}
    </QueryView>
  );
}
