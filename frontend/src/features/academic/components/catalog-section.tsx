import { useState } from "react";

import type { Catalog } from "../../../shared/api/types";
import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { Button, IconButton } from "../../../shared/ui/button";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { TextField } from "../../../shared/ui/field";
import { ConfirmDialog, Dialog } from "../../../shared/ui/layout";
import { Alert, Card } from "../../../shared/ui/surface";
import { useAllSubjects, useDeleteCatalog, useMajors, useSaveCatalog } from "../api/academic";

type Kind = "majors" | "subjects";

const copy = {
  majors: {
    add: "academic.add_major",
    edit: "academic.edit_major",
    empty: "academic.no_majors",
    remove: "academic.delete_major",
    code_hint: "academic.major_code_hint",
  },
  subjects: {
    add: "academic.add_subject",
    edit: "academic.edit_subject",
    empty: "academic.no_subjects",
    remove: "academic.delete_subject",
    code_hint: "academic.subject_code_hint",
  },
} as const;

function CatalogDialog({ kind, item, onClose }: { kind: Kind; item: Catalog | null; onClose: () => void }) {
  const save = useSaveCatalog(kind);
  const [code, setCode] = useState(item?.code ?? "");
  const [name, setName] = useState(item?.name ?? "");
  return (
    <Dialog
      open
      title={t(item ? copy[kind].edit : copy[kind].add)}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t("ui.cancel")}</Button>
          <Button type="submit" form="catalog-form" variant="primary" disabled={save.isPending}>
            {save.isPending ? t("ui.saving") : t("ui.save")}
          </Button>
        </>
      }
    >
      <form
        id="catalog-form"
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          save.mutate(
            { id: item?.id, body: { code: code.trim().toUpperCase(), name: name.trim() } },
            { onSuccess: onClose },
          );
        }}
      >
        <TextField
          label={t("academic.code")}
          hint={t(copy[kind].code_hint)}
          value={code}
          onChange={(event) => setCode(event.target.value)}
          error={fieldError(save.error, "code")}
          required
        />
        <TextField
          label={t("academic.name")}
          value={name}
          onChange={(event) => setName(event.target.value)}
          error={fieldError(save.error, "name")}
          required
        />
        {save.isError && <Alert tone="danger">{errorMessage(save.error)}</Alert>}
      </form>
    </Dialog>
  );
}

export function CatalogSection({ kind }: { kind: Kind }) {
  const subjects = useAllSubjects();
  const majors = useMajors();
  const list = kind === "majors" ? majors : subjects;
  const remove = useDeleteCatalog(kind);
  const [editing, setEditing] = useState<Catalog | "new" | null>(null);
  const [deleting, setDeleting] = useState<Catalog | null>(null);
  const closeDelete = () => {
    remove.reset();
    setDeleting(null);
  };
  return (
    <div className="flex flex-col gap-4">
      <div className="flex justify-end">
        <Button variant="primary" icon="plus" onClick={() => setEditing("new")}>
          {t(copy[kind].add)}
        </Button>
      </div>
      <QueryView query={list}>
        {(items) =>
          items.length === 0 ? (
            <EmptyState icon="layers" title={t(copy[kind].empty)} />
          ) : (
            <Card className="p-2">
              <ul className="flex flex-col divide-y divide-line">
                {items.map((item) => (
                  <li key={item.id} className="flex items-center gap-3 px-3 py-2">
                    <span className="w-20 shrink-0 font-mono text-sm font-bold text-brand-text">
                      {item.code}
                    </span>
                    <span className="min-w-0 flex-1 font-semibold">{item.name}</span>
                    <IconButton icon="edit" label={t("ui.edit")} onClick={() => setEditing(item)} />
                    <IconButton icon="trash" label={t("ui.delete")} onClick={() => setDeleting(item)} />
                  </li>
                ))}
              </ul>
            </Card>
          )
        }
      </QueryView>
      {editing !== null && (
        <CatalogDialog
          kind={kind}
          item={editing === "new" ? null : editing}
          onClose={() => setEditing(null)}
        />
      )}
      <ConfirmDialog
        open={deleting !== null}
        danger
        title={t(copy[kind].remove)}
        message={
          remove.isError
            ? errorMessage(remove.error)
            : t("academic.delete_named", { name: deleting?.name ?? "" })
        }
        confirmLabel={t("ui.delete")}
        pending={remove.isPending}
        error={remove.error}
        onConfirm={() => deleting && remove.mutate(deleting.id, { onSuccess: closeDelete })}
        onClose={closeDelete}
      />
    </div>
  );
}
