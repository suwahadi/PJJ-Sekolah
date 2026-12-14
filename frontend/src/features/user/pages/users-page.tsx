import { useState } from "react";
import { Link, useSearchParams } from "react-router";

import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button, ButtonLink } from "../../../shared/ui/button";
import { ExportMenu } from "../../../shared/ui/export-menu";
import { EmptyState, ErrorState, Loading } from "../../../shared/ui/feedback";
import { FilterBar } from "../../../shared/ui/filter-bar";
import { SelectField, TextField } from "../../../shared/ui/field";
import { Icon } from "../../../shared/ui/icon";
import { PageHeader, Segmented } from "../../../shared/ui/layout";
import { Avatar, Badge, Card } from "../../../shared/ui/surface";
import { useAdminClasses } from "../../academic/api/academic";
import { type AccountFilter, type AccountKind, accountExportUrl, useAccounts } from "../api/users";

const emptyFilter: AccountFilter = { q: "", is_active: "", gender: "", class_id: "" };

export default function UsersPage() {
  const [params, setParams] = useSearchParams();
  const kind: AccountKind = params.get("tab") === "teachers" ? "teachers" : "students";
  const [draft, setDraft] = useState(emptyFilter);
  const [filter, setFilter] = useState(emptyFilter);
  const classes = useAdminClasses();
  const accounts = useAccounts(kind, filter);
  const items = accounts.data?.pages.flatMap((page) => page.data) ?? [];

  const switchKind = (next: AccountKind) => {
    setParams({ tab: next }, { replace: true });
    setDraft(emptyFilter);
    setFilter(emptyFilter);
  };
  const apply = () => setFilter({ ...draft, q: draft.q.trim() });
  const active = [filter.is_active, filter.gender, kind === "students" ? filter.class_id : ""].filter(
    Boolean,
  ).length;

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t("nav.users")}
        description={t("users.page_intro")}
        actions={
          <>
            <ExportMenu
              label={t("users.export")}
              items={[
                { label: t("users.export_xlsx"), href: accountExportUrl(kind, filter, "xlsx") },
                { label: t("users.export_csv"), href: accountExportUrl(kind, filter, "csv") },
              ]}
            />
            <ButtonLink to={`/admin/imports/${kind}`} icon="upload">
              {t("users.import")}
            </ButtonLink>
            <ButtonLink to={`/admin/users/${kind}/new`} variant="primary" icon="plus">
              {kind === "teachers" ? t("users.add_teacher") : t("users.add_student")}
            </ButtonLink>
          </>
        }
      />
      <Segmented
        items={[
          { id: "students", label: t("users.students") },
          { id: "teachers", label: t("users.teachers") },
        ]}
        value={kind}
        onChange={switchKind}
        label={t("nav.users")}
      />
      <FilterBar
        onSubmit={apply}
        active={active}
        search={
          <TextField
            type="search"
            hideLabel
            label={kind === "teachers" ? t("users.search_teacher") : t("users.search_student")}
            placeholder={kind === "teachers" ? t("users.search_teacher") : t("users.search_student")}
            value={draft.q}
            onChange={(event) => setDraft({ ...draft, q: event.target.value })}
          />
        }
      >
        <SelectField
          label={t("users.status")}
          value={draft.is_active}
          onChange={(event) =>
            setDraft({ ...draft, is_active: event.target.value as AccountFilter["is_active"] })
          }
          wrapperClassName="xl:w-44"
        >
          <option value="">{t("users.status_all")}</option>
          <option value="true">{t("users.status_active")}</option>
          <option value="false">{t("users.status_inactive")}</option>
        </SelectField>
        <SelectField
          label={t("users.gender")}
          value={draft.gender}
          onChange={(event) => setDraft({ ...draft, gender: event.target.value as AccountFilter["gender"] })}
          wrapperClassName="xl:w-44"
        >
          <option value="">{t("users.status_all")}</option>
          <option value="male">{t("users.gender_male")}</option>
          <option value="female">{t("users.gender_female")}</option>
          <option value="unset">{t("users.gender_unset")}</option>
        </SelectField>
        {kind === "students" && (
          <SelectField
            label={t("teaching.class")}
            value={draft.class_id}
            onChange={(event) => setDraft({ ...draft, class_id: event.target.value })}
            wrapperClassName="xl:w-44"
          >
            <option value="">{t("teaching.all_classes")}</option>
            {(classes.data ?? []).map((option) => (
              <option key={option.id} value={option.id}>
                {option.name}
              </option>
            ))}
          </SelectField>
        )}
      </FilterBar>
      {accounts.isPending ? (
        <Loading />
      ) : accounts.isError ? (
        <ErrorState error={accounts.error} onRetry={() => void accounts.refetch()} />
      ) : items.length === 0 ? (
        <EmptyState icon="users" title={t("users.empty")} />
      ) : (
        <Card className="p-2">
          <ul className="flex flex-col divide-y divide-line">
            {items.map((account) => (
              <li key={account.id}>
                <Link
                  to={`/admin/users/${kind}/${account.id}`}
                  className="flex min-h-16 items-center gap-3 rounded-xl px-3 py-2.5 hover:bg-subtle"
                >
                  <Avatar name={account.full_name} className="size-10" />
                  <div className="min-w-0 flex-1">
                    <p className="truncate font-semibold">{account.full_name}</p>
                    <p className="truncate text-sm text-muted">
                      {[
                        account.nisn ?? account.nip,
                        account.gender === "male"
                          ? t("users.gender_male")
                          : account.gender === "female"
                            ? t("users.gender_female")
                            : null,
                        account.class_name,
                      ]
                        .filter(Boolean)
                        .join(" · ")}
                      {" · "}
                      {account.last_login_at
                        ? t("member.last_login", { time: formatDateTime(account.last_login_at) })
                        : t("member.never_login")}
                    </p>
                    {(account.must_change_password || !account.is_active || !account.gender) && (
                      <div className="mt-1.5 flex flex-wrap gap-1.5">
                        {!account.gender && <Badge tone="neutral">{t("users.gender_missing")}</Badge>}
                        {account.must_change_password && (
                          <Badge tone="warn">{t("homeroom.initial_password")}</Badge>
                        )}
                        {!account.is_active && <Badge tone="neutral">{t("homeroom.inactive")}</Badge>}
                      </div>
                    )}
                  </div>
                  <Icon name="right" className="size-5 text-muted" />
                </Link>
              </li>
            ))}
          </ul>
          {accounts.hasNextPage && (
            <div className="flex justify-center p-3">
              <Button onClick={() => void accounts.fetchNextPage()} disabled={accounts.isFetchingNextPage}>
                {t("ui.load_more")}
              </Button>
            </div>
          )}
        </Card>
      )}
    </div>
  );
}
