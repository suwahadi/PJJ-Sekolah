import { useState } from "react";
import { useNavigate, useParams } from "react-router";

import type { FileInfo, Meeting } from "../../../shared/api/types";
import { fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { QueryView } from "../../../shared/ui/feedback";
import { TextAreaField, TextField } from "../../../shared/ui/field";
import { FormCard, FormSection, numberOrUndefined } from "../../../shared/ui/form";
import { PageHeader } from "../../../shared/ui/layout";
import { type PublishStatus, PublishFields } from "../../../shared/ui/publish-fields";
import { useClassroom } from "../../classroom/api/classrooms";
import { FilePicker } from "../../upload/components/file-picker";
import { useMeeting, useSaveMeeting } from "../api/meetings";

function MeetingForm({ classroomId, meeting }: { classroomId: string; meeting?: Meeting }) {
  const navigate = useNavigate();
  const classroom = useClassroom(classroomId);
  const save = useSaveMeeting(classroomId, meeting?.id);
  const [number, setNumber] = useState(meeting ? String(meeting.number) : "");
  const [title, setTitle] = useState(meeting?.title ?? "");
  const [content, setContent] = useState(meeting?.content ?? "");
  const [video, setVideo] = useState(meeting?.video_embed_url ?? "");
  const [files, setFiles] = useState<FileInfo[]>(meeting?.attachments ?? []);
  const [status, setStatus] = useState<PublishStatus>(meeting?.status ?? "draft");
  const [publishAt, setPublishAt] = useState(meeting?.publish_at ?? "");
  const back = meeting ? `/meetings/${meeting.id}` : `/classrooms/${classroomId}`;

  const submit = () => {
    const parsedNumber = numberOrUndefined(number);
    save.mutate(
      {
        title: title.trim(),
        status,
        ...(parsedNumber !== undefined ? { number: parsedNumber } : {}),
        ...(content.trim() ? { content: content.trim() } : {}),
        ...(video.trim() ? { video_url: video.trim() } : {}),
        ...(status === "published" && publishAt ? { publish_at: publishAt } : {}),
        attachment_ids: files.map((file) => file.id),
      },
      { onSuccess: (saved) => void navigate(`/meetings/${saved.id}`) },
    );
  };

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
      <PageHeader
        crumbs={[
          { label: t("nav.classrooms"), to: "/classrooms" },
          ...(classroom.data
            ? [
                {
                  label: `${classroom.data.subject_name} · ${classroom.data.class_name}`,
                  to: `/classrooms/${classroomId}`,
                },
              ]
            : []),
        ]}
        title={meeting ? t("meeting.edit_title") : t("meeting.create_title")}
      />
      <FormCard
        onSubmit={submit}
        error={save.error}
        pending={save.isPending}
        submitLabel={t("ui.save")}
        onCancel={() => void navigate(back)}
      >
        <FormSection title={t("meeting.section_content")}>
          <div className="grid gap-4 sm:grid-cols-[120px_1fr]">
            <TextField
              label={t("meeting.number_label")}
              inputMode="numeric"
              value={number}
              onChange={(event) => setNumber(event.target.value)}
              hint={t("meeting.number_hint")}
              error={fieldError(save.error, "number")}
            />
            <TextField
              label={t("meeting.title_label")}
              value={title}
              onChange={(event) => setTitle(event.target.value)}
              required
              error={fieldError(save.error, "title")}
            />
          </div>
          <TextAreaField
            label={t("meeting.content_label")}
            value={content}
            onChange={(event) => setContent(event.target.value)}
            rows={8}
            error={fieldError(save.error, "content")}
          />
          <TextField
            label={t("meeting.video_label")}
            type="url"
            inputMode="url"
            value={video}
            onChange={(event) => setVideo(event.target.value)}
            hint={t("meeting.video_hint")}
            error={fieldError(save.error, "video_url")}
          />
          <FilePicker purpose="material" label={t("meeting.attachments")} files={files} onChange={setFiles} />
        </FormSection>
        <PublishFields
          status={status}
          publishAt={publishAt}
          onStatus={setStatus}
          onPublishAt={setPublishAt}
          error={save.error}
        />
      </FormCard>
    </div>
  );
}

export default function MeetingFormPage() {
  const { classroomId = "", meetingId = "" } = useParams();
  const meeting = useMeeting(meetingId);
  if (!meetingId) {
    return <MeetingForm classroomId={classroomId} />;
  }
  return (
    <QueryView query={meeting}>
      {(data) => <MeetingForm classroomId={data.classroom_id} meeting={data} />}
    </QueryView>
  );
}
