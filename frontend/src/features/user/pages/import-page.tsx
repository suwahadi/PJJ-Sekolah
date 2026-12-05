import { useState } from "react";
import { useParams } from "react-router";

import type { ImportJob } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button, ButtonLink, buttonClass } from "../../../shared/ui/button";
import { Icon } from "../../../shared/ui/icon";
import { PageHeader } from "../../../shared/ui/layout";
import { Alert, Badge, Card, CardTitle, Stat } from "../../../shared/ui/surface";
import {
  type AccountKind,
  importTemplateUrl,
  useCommitImport,
  useImportJob,
  useUploadImport,
} from "../api/users";

function Preview({ job, kind, onRestart }: { job: ImportJob; kind: AccountKind; onRestart: () => void }) {
  const commit = useCommitImport();
  const busy = job.status === "committing";
  return (
    <div className="flex flex-col gap-4">
      <div className="grid grid-cols-3 gap-2 sm:gap-3">
        <Stat label={t("import.total_rows")} value={job.total_rows} />
        <Stat label={t("import.valid_rows")} value={job.valid_count} tone="ok" />
        <Stat
          label={t("import.error_rows")}
          value={job.error_count}
          tone={job.error_count > 0 ? "danger" : undefined}
        />
      </div>
      {job.status === "committed" && (
        <Alert tone="ok">{t("import.committed", { count: job.valid_count })}</Alert>
      )}
      {job.status === "failed" && <Alert tone="danger">{job.failure_message ?? t("import.failed")}</Alert>}
      {busy && <Alert tone="info">{t("import.committing")}</Alert>}
      {job.errors.length > 0 && (
        <Card className="flex flex-col gap-3 p-5">
          <CardTitle icon="alert">{t("import.errors_title")}</CardTitle>
          <p className="text-sm text-muted">{t("import.errors_hint")}</p>
          <ul className="flex flex-col divide-y divide-line">
            {job.errors.map((issue) => (
              <li key={`${issue.line}-${issue.field}-${issue.code}`} className="flex gap-3 py-2 text-[15px]">
                <span className="w-20 shrink-0 font-bold text-danger">
                  {t("import.line", { line: issue.line })}
                </span>
                <span className="min-w-0 flex-1">
                  <span className="font-semibold">{issue.field}</span>: {issue.message}
                </span>
              </li>
            ))}
          </ul>
        </Card>
      )}
      {job.sample.length > 0 && (
        <Card className="flex flex-col gap-3 p-5">
          <CardTitle icon="list">{t("import.sample_title")}</CardTitle>
          <ul className="flex flex-col divide-y divide-line">
            {job.sample.map((row) => (
              <li key={row.line} className="flex flex-wrap items-center gap-x-3 gap-y-1 py-2 text-[15px]">
                <span className="w-24 shrink-0 font-mono text-sm text-muted">{row.identifier}</span>
                <span className="min-w-0 flex-1 font-semibold">{row.full_name}</span>
                {row.class_name && <Badge tone="brand">{row.class_name}</Badge>}
              </li>
            ))}
          </ul>
        </Card>
      )}
      {commit.isError && <Alert tone="danger">{errorMessage(commit.error)}</Alert>}
      <div className="flex flex-col-reverse gap-2.5 sm:flex-row sm:justify-end">
        {job.status === "committed" ? (
          <ButtonLink to={`/admin/users?tab=${kind}`} variant="primary" icon="users">
            {t("import.see_users")}
          </ButtonLink>
        ) : (
          <>
            <Button onClick={onRestart} disabled={busy}>
              {t("import.choose_other")}
            </Button>
            {job.status === "previewed" && (
              <Button
                variant="primary"
                icon="check"
                disabled={job.error_count > 0 || job.valid_count === 0 || commit.isPending}
                onClick={() => commit.mutate(job.id)}
              >
                {t("import.commit", { count: job.valid_count })}
              </Button>
            )}
          </>
        )}
      </div>
    </div>
  );
}

export default function ImportPage() {
  const { kind: kindParam } = useParams();
  const kind: AccountKind = kindParam === "teachers" ? "teachers" : "students";
  const upload = useUploadImport(kind);
  const [jobId, setJobId] = useState("");
  const job = useImportJob(jobId);
  const current = job.data;

  const choose = (file: File | undefined) => {
    if (!file) {
      return;
    }
    upload.mutate(file, { onSuccess: (created) => setJobId(created.id) });
  };

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        crumbs={[{ label: t("nav.users"), to: `/admin/users?tab=${kind}` }]}
        title={kind === "teachers" ? t("import.title_teachers") : t("import.title_students")}
        description={t("import.intro")}
      />
      {current ? (
        <Preview
          job={current}
          kind={kind}
          onRestart={() => {
            setJobId("");
            upload.reset();
          }}
        />
      ) : (
        <Card className="flex flex-col gap-5 p-5 md:p-7">
          <ol className="flex flex-col gap-4 text-[15px]">
            <li className="flex flex-col gap-2">
              <p className="font-bold">{t("import.step_template")}</p>
              <div className="flex flex-wrap gap-2">
                <a href={importTemplateUrl(kind, "xlsx")} className={buttonClass("secondary", "sm")} download>
                  <Icon name="download" />
                  {t("import.template_xlsx")}
                </a>
                <a href={importTemplateUrl(kind, "csv")} className={buttonClass("secondary", "sm")} download>
                  <Icon name="download" />
                  {t("import.template_csv")}
                </a>
              </div>
            </li>
            <li className="flex flex-col gap-2">
              <p className="font-bold">{t("import.step_fill")}</p>
              <p className="text-muted">
                {kind === "teachers" ? t("import.columns_teachers") : t("import.columns_students")}
              </p>
            </li>
            <li className="flex flex-col gap-2">
              <p className="font-bold">{t("import.step_upload")}</p>
              <label className={buttonClass("primary", "md", "self-start cursor-pointer")}>
                <Icon name="upload" />
                {upload.isPending ? t("import.checking") : t("import.choose_file")}
                <input
                  type="file"
                  accept=".xlsx,.csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet,text/csv"
                  className="sr-only"
                  disabled={upload.isPending}
                  onChange={(event) => {
                    choose(event.target.files?.[0]);
                    event.target.value = "";
                  }}
                />
              </label>
            </li>
          </ol>
          {upload.isError && <Alert tone="danger">{errorMessage(upload.error)}</Alert>}
        </Card>
      )}
    </div>
  );
}
