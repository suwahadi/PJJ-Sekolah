import { type FormEvent, useState } from "react";
import { Link } from "react-router";

import type { Thread } from "../../../shared/api/types";
import { errorMessage, fieldError } from "../../../shared/lib/errors";
import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { TextAreaField, TextField } from "../../../shared/ui/field";
import { Icon } from "../../../shared/ui/icon";
import { Dialog } from "../../../shared/ui/layout";
import { Alert, Badge, Card } from "../../../shared/ui/surface";
import { useClassroomContext } from "../../classroom/components/classroom-context";
import { useCreateThread, useThreads } from "../api/discussions";

function ThreadRow({ thread }: { thread: Thread }) {
  return (
    <Link to={`/threads/${thread.id}`} className="group block rounded-2xl">
      <Card className="flex items-center gap-4 px-4 py-4 transition-colors group-hover:border-line-strong md:px-5">
        <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-brand-soft text-brand-text">
          <Icon name="chat" />
        </span>
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-2">
            {thread.pinned && <Badge tone="warn">{t("discussion.pinned")}</Badge>}
            <p className="text-[17px] leading-snug font-bold text-brand-text">{thread.title}</p>
          </div>
          <p className="mt-1 text-sm text-muted">
            {thread.author.full_name} · {t("discussion.replies", { count: thread.post_count })} ·{" "}
            {formatDateTime(thread.last_activity_at)}
          </p>
        </div>
      </Card>
    </Link>
  );
}

function NewThread({ classroomId }: { classroomId: string }) {
  const create = useCreateThread(classroomId);
  const [open, setOpen] = useState(false);
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");
  const submit = (event: FormEvent) => {
    event.preventDefault();
    create.mutate(
      { title: title.trim(), body: body.trim() },
      {
        onSuccess: () => {
          setOpen(false);
          setTitle("");
          setBody("");
        },
      },
    );
  };
  return (
    <>
      <Button
        variant="primary"
        icon="plus"
        onClick={() => setOpen(true)}
        className="w-full sm:w-auto sm:self-start"
      >
        {t("discussion.new")}
      </Button>
      <Dialog open={open} title={t("discussion.new")} onClose={() => setOpen(false)}>
        <form onSubmit={submit} className="flex flex-col gap-4">
          <TextField
            label={t("discussion.title_label")}
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            maxLength={120}
            error={fieldError(create.error, "title")}
            required
          />
          <TextAreaField
            label={t("discussion.body_label")}
            value={body}
            onChange={(e) => setBody(e.target.value)}
            rows={5}
            error={fieldError(create.error, "body")}
            required
          />
          {create.isError && !fieldError(create.error, "title") && !fieldError(create.error, "body") && (
            <Alert tone="danger">{errorMessage(create.error)}</Alert>
          )}
          <div className="grid grid-cols-2 gap-3">
            <Button onClick={() => setOpen(false)}>{t("ui.cancel")}</Button>
            <Button
              type="submit"
              variant="primary"
              disabled={create.isPending || !title.trim() || !body.trim()}
            >
              {t("discussion.post")}
            </Button>
          </div>
        </form>
      </Dialog>
    </>
  );
}

export default function DiscussionsTab() {
  const { classroom } = useClassroomContext();
  const threads = useThreads(classroom.id);
  return (
    <section aria-label={t("classroom.tab_discussions")} className="flex flex-col gap-3">
      <NewThread classroomId={classroom.id} />
      <QueryView query={threads}>
        {(items) =>
          items.length === 0 ? (
            <EmptyState icon="chat" title={t("discussion.empty")} />
          ) : (
            [...items]
              .sort(
                (a, b) =>
                  Number(b.pinned) - Number(a.pinned) || b.last_activity_at.localeCompare(a.last_activity_at),
              )
              .map((thread) => <ThreadRow key={thread.id} thread={thread} />)
          )
        }
      </QueryView>
    </section>
  );
}
