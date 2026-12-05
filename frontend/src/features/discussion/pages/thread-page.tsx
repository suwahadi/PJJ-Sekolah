import { type FormEvent, useState } from "react";
import { useNavigate, useParams } from "react-router";

import type { Post } from "../../../shared/api/types";
import { cn } from "../../../shared/lib/cn";
import { errorMessage } from "../../../shared/lib/errors";
import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button, IconButton } from "../../../shared/ui/button";
import { QueryView } from "../../../shared/ui/feedback";
import { ConfirmDialog, PageHeader } from "../../../shared/ui/layout";
import { Alert, Avatar, Badge, Card } from "../../../shared/ui/surface";
import { useClassroom } from "../../classroom/api/classrooms";
import {
  useCreatePost,
  useDeletePost,
  useDeleteThread,
  usePinPost,
  usePosts,
  useThread,
} from "../api/discussions";

function PostItem({ post, threadId }: { post: Post; threadId: string }) {
  const remove = useDeletePost(threadId);
  const pin = usePinPost(threadId);
  const [confirm, setConfirm] = useState(false);
  return (
    <li
      className={cn(
        "flex gap-3 rounded-2xl border bg-surface p-4",
        post.pinned ? "border-accent-strong" : "border-line",
      )}
    >
      <Avatar name={post.author.full_name} />
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-bold">{post.author.full_name}</span>
          {post.author.role !== "student" && <Badge tone="brand">{t(`role.${post.author.role}`)}</Badge>}
          {post.pinned && <Badge tone="warn">{t("discussion.pinned")}</Badge>}
          <span className="text-sm text-muted">{formatDateTime(post.created_at)}</span>
        </div>
        <p className="mt-1.5 text-base leading-relaxed whitespace-pre-line">{post.body}</p>
        {pin.isError && (
          <Alert tone="danger" className="mt-2">
            {errorMessage(pin.error)}
          </Alert>
        )}
      </div>
      <div className="flex shrink-0 flex-col gap-1">
        {post.can_pin && (
          <IconButton
            icon="flag"
            label={post.pinned ? t("discussion.unpin") : t("discussion.pin")}
            disabled={pin.isPending}
            onClick={() => pin.mutate({ id: post.id, pinned: !post.pinned })}
          />
        )}
        {post.can_delete && (
          <IconButton icon="trash" label={t("discussion.delete_post")} onClick={() => setConfirm(true)} />
        )}
      </div>
      <ConfirmDialog
        open={confirm}
        title={t("discussion.delete_post")}
        message={t("discussion.delete_post_confirm")}
        confirmLabel={t("ui.delete")}
        danger
        pending={remove.isPending}
        error={remove.error}
        onConfirm={() => remove.mutate(post.id, { onSuccess: () => setConfirm(false) })}
        onClose={() => setConfirm(false)}
      />
    </li>
  );
}

function Reply({ threadId }: { threadId: string }) {
  const create = useCreatePost(threadId);
  const [body, setBody] = useState("");
  const submit = (event: FormEvent) => {
    event.preventDefault();
    create.mutate(body.trim(), { onSuccess: () => setBody("") });
  };
  return (
    <form onSubmit={submit} className="flex flex-col gap-3">
      <label htmlFor="reply" className="text-base font-semibold text-soft">
        {t("discussion.reply_label")}
      </label>
      <textarea
        id="reply"
        value={body}
        onChange={(event) => setBody(event.target.value)}
        rows={3}
        maxLength={10000}
        className="w-full rounded-xl border border-line-strong bg-white px-4 py-3 text-base focus:border-brand focus:outline-none"
      />
      {create.isError && <Alert tone="danger">{errorMessage(create.error)}</Alert>}
      <Button
        type="submit"
        variant="primary"
        icon="send"
        disabled={create.isPending || !body.trim()}
        className="w-full sm:w-auto sm:self-end"
      >
        {t("discussion.send")}
      </Button>
    </form>
  );
}

export default function ThreadPage() {
  const { threadId = "" } = useParams();
  const navigate = useNavigate();
  const thread = useThread(threadId);
  const posts = usePosts(threadId);
  const classroom = useClassroom(thread.data?.classroom_id ?? "");
  const removeThread = useDeleteThread(thread.data?.classroom_id ?? "");
  const [confirm, setConfirm] = useState(false);
  return (
    <QueryView query={thread}>
      {(data) => {
        const room = classroom.data;
        return (
          <div className="flex max-w-3xl flex-col gap-6">
            <PageHeader
              crumbs={[
                { label: t("nav.classrooms"), to: "/classrooms" },
                ...(room
                  ? [
                      {
                        label: `${room.subject_name} · ${room.class_name}`,
                        to: `/classrooms/${room.id}/discussions`,
                      },
                    ]
                  : []),
              ]}
              eyebrow={`${data.author.full_name} · ${formatDateTime(data.created_at)}`}
              title={data.title}
              actions={
                data.can_delete ? (
                  <Button icon="trash" onClick={() => setConfirm(true)}>
                    {t("discussion.delete_thread")}
                  </Button>
                ) : undefined
              }
            />
            <Card className="p-5">
              <p className="text-[16px] leading-relaxed whitespace-pre-line">{data.body}</p>
            </Card>
            <QueryView query={posts}>
              {(items) => (
                <ul className="flex flex-col gap-3">
                  {[...items]
                    .sort(
                      (a, b) =>
                        Number(b.pinned) - Number(a.pinned) || a.created_at.localeCompare(b.created_at),
                    )
                    .map((post) => (
                      <PostItem key={post.id} post={post} threadId={data.id} />
                    ))}
                </ul>
              )}
            </QueryView>
            <Card className="p-5">
              <Reply threadId={data.id} />
            </Card>
            <ConfirmDialog
              open={confirm}
              title={t("discussion.delete_thread")}
              message={t("discussion.delete_thread_confirm")}
              confirmLabel={t("ui.delete")}
              danger
              pending={removeThread.isPending}
              error={removeThread.error}
              onConfirm={() =>
                removeThread.mutate(data.id, {
                  onSuccess: () => void navigate(`/classrooms/${data.classroom_id}/discussions`),
                })
              }
              onClose={() => setConfirm(false)}
            />
          </div>
        );
      }}
    </QueryView>
  );
}
