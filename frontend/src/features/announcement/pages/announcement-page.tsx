import { useState } from "react";
import { useNavigate, useParams } from "react-router";

import { errorMessage } from "../../../shared/lib/errors";
import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { QueryView } from "../../../shared/ui/feedback";
import { Button, ButtonLink } from "../../../shared/ui/button";
import { ConfirmDialog, PageHeader } from "../../../shared/ui/layout";
import { Card } from "../../../shared/ui/surface";
import { useAnnouncement, useDeleteAnnouncement } from "../api/announcements";
import { audienceLabel } from "../components/announcement-card";

function ManageActions({ id }: { id: string }) {
  const navigate = useNavigate();
  const remove = useDeleteAnnouncement();
  const [confirming, setConfirming] = useState(false);
  return (
    <>
      <ButtonLink to={`/announcements/${id}/edit`} icon="edit">
        {t("ui.edit")}
      </ButtonLink>
      <Button variant="danger" icon="trash" onClick={() => setConfirming(true)}>
        {t("ui.delete")}
      </Button>
      <ConfirmDialog
        open={confirming}
        title={t("announcement.delete_title")}
        message={remove.isError ? errorMessage(remove.error) : t("announcement.delete_confirm")}
        confirmLabel={t("ui.delete")}
        danger
        pending={remove.isPending}
        onConfirm={() =>
          remove.mutate(id, { onSuccess: () => void navigate("/announcements", { replace: true }) })
        }
        onClose={() => setConfirming(false)}
      />
    </>
  );
}

export default function AnnouncementPage() {
  const { announcementId = "" } = useParams();
  const announcement = useAnnouncement(announcementId);
  return (
    <QueryView query={announcement}>
      {(data) => (
        <div className="flex max-w-3xl flex-col gap-6">
          <PageHeader
            crumbs={[{ label: t("nav.announcements"), to: "/announcements" }]}
            eyebrow={`${data.author.full_name} · ${formatDateTime(data.visible_from)}`}
            title={data.title}
            meta={<span>{audienceLabel(data)}</span>}
            actions={data.can_manage ? <ManageActions id={data.id} /> : undefined}
          />
          <Card className="p-5 md:p-7">
            <p className="text-[17px] leading-relaxed whitespace-pre-line">{data.body}</p>
          </Card>
        </div>
      )}
    </QueryView>
  );
}
