import { useState } from "react";
import { useNavigate, useParams } from "react-router";

import type { Announcement, AnnouncementInput } from "../../../shared/api/types";
import { fieldError } from "../../../shared/lib/errors";
import { t } from "../../../shared/lib/i18n";
import { QueryView } from "../../../shared/ui/feedback";
import { CheckboxField, SelectField, TextAreaField, TextField } from "../../../shared/ui/field";
import { DateTimeField, FormCard, FormSection } from "../../../shared/ui/form";
import { PageHeader } from "../../../shared/ui/layout";
import { useMe } from "../../auth/api/auth";
import { useClassrooms } from "../../classroom/api/classrooms";
import { useAnnouncement, useClassOptions, useSaveAnnouncement } from "../api/announcements";

type Audience = AnnouncementInput["audience"];

interface Target {
  id: string;
  label: string;
}

function AnnouncementForm({ announcement }: { announcement?: Announcement }) {
  const navigate = useNavigate();
  const me = useMe();
  const user = me.data?.user;
  const isAdmin = user?.role === "admin";
  const homeroom = user?.homeroom_class_id ?? null;
  const classrooms = useClassrooms();
  const classes = useClassOptions(isAdmin);
  const save = useSaveAnnouncement(announcement?.id);
  const audiences: Audience[] = isAdmin
    ? ["all", "students", "teachers", "classes", "classrooms"]
    : homeroom
      ? ["classrooms", "classes"]
      : ["classrooms"];
  const [title, setTitle] = useState(announcement?.title ?? "");
  const [body, setBody] = useState(announcement?.body ?? "");
  const [audience, setAudience] = useState<Audience>(announcement?.audience ?? audiences[0] ?? "classrooms");
  const [targets, setTargets] = useState<string[]>(announcement?.targets.map((target) => target.id) ?? []);
  const [pinned, setPinned] = useState(announcement?.pinned ?? false);
  const [visibleFrom, setVisibleFrom] = useState(announcement?.visible_from ?? "");
  const [visibleUntil, setVisibleUntil] = useState(announcement?.visible_until ?? "");
  const error = save.error;

  const classroomTargets: Target[] = (classrooms.data ?? [])
    .filter((room) => isAdmin || room.can_manage)
    .map((room) => ({ id: room.id, label: `${room.subject_name} · ${room.class_name}` }));
  const classTargets: Target[] = isAdmin
    ? (classes.data ?? []).map((item) => ({ id: item.id, label: item.name }))
    : [];
  const options = audience === "classrooms" ? classroomTargets : audience === "classes" ? classTargets : [];
  const needsTargets = audience === "classrooms" || (audience === "classes" && isAdmin);

  const changeAudience = (next: Audience) => {
    setAudience(next);
    setTargets(next === "classes" && !isAdmin && homeroom ? [homeroom] : []);
  };
  const toggle = (id: string) =>
    setTargets((current) =>
      current.includes(id) ? current.filter((item) => item !== id) : [...current, id],
    );

  const submit = () =>
    save.mutate(
      {
        title: title.trim(),
        body: body.trim(),
        audience,
        pinned,
        visible_from: visibleFrom || null,
        visible_until: visibleUntil || null,
        ...(audience === "classes" || audience === "classrooms"
          ? { target_ids: audience === "classes" && !isAdmin && homeroom ? [homeroom] : targets }
          : {}),
      },
      { onSuccess: (saved) => void navigate(`/announcements/${saved.id}`) },
    );

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
      <PageHeader
        crumbs={[{ label: t("nav.announcements"), to: "/announcements" }]}
        title={announcement ? t("announcement.edit_title") : t("announcement.create_title")}
      />
      <FormCard
        onSubmit={submit}
        error={error}
        pending={save.isPending}
        submitLabel={t("announcement.publish")}
        onCancel={() => void navigate(-1)}
      >
        <FormSection title={t("announcement.section_content")}>
          <TextField
            label={t("discussion.title_label")}
            value={title}
            onChange={(event) => setTitle(event.target.value)}
            required
            error={fieldError(error, "title")}
          />
          <TextAreaField
            label={t("discussion.body_label")}
            value={body}
            onChange={(event) => setBody(event.target.value)}
            rows={8}
            required
            error={fieldError(error, "body")}
          />
        </FormSection>
        <FormSection title={t("announcement.section_audience")}>
          <SelectField
            label={t("announcement.audience")}
            value={audience}
            onChange={(event) => changeAudience(event.target.value as Audience)}
            error={fieldError(error, "audience")}
          >
            {audiences.map((value) => (
              <option key={value} value={value}>
                {t(`announcement.audience_${value}`)}
              </option>
            ))}
          </SelectField>
          {audience === "classes" && !isAdmin && (
            <p className="text-sm text-muted">{t("announcement.homeroom_hint")}</p>
          )}
          {needsTargets && (
            <fieldset className="flex flex-col gap-1">
              <legend className="mb-1 text-[15px] font-semibold text-soft">
                {t("announcement.targets")}
              </legend>
              {fieldError(error, "target_ids") && (
                <p className="text-sm font-semibold text-danger">{fieldError(error, "target_ids")}</p>
              )}
              <div className="grid gap-1 sm:grid-cols-2">
                {options.map((option) => (
                  <CheckboxField
                    key={option.id}
                    label={option.label}
                    checked={targets.includes(option.id)}
                    onChange={() => toggle(option.id)}
                  />
                ))}
              </div>
            </fieldset>
          )}
        </FormSection>
        <FormSection title={t("announcement.section_display")}>
          <div className="grid gap-4 sm:grid-cols-2">
            <DateTimeField
              label={t("announcement.visible_from")}
              hint={t("announcement.visible_from_hint")}
              value={visibleFrom}
              onChange={setVisibleFrom}
              error={fieldError(error, "visible_from")}
            />
            <DateTimeField
              label={t("announcement.visible_until")}
              hint={t("announcement.visible_until_hint")}
              value={visibleUntil}
              onChange={setVisibleUntil}
              error={fieldError(error, "visible_until")}
            />
          </div>
          <CheckboxField
            label={t("announcement.pin")}
            checked={pinned}
            onChange={(event) => setPinned(event.target.checked)}
          />
        </FormSection>
      </FormCard>
    </div>
  );
}

export default function AnnouncementFormPage() {
  const { announcementId = "" } = useParams();
  const announcement = useAnnouncement(announcementId);
  if (!announcementId) {
    return <AnnouncementForm />;
  }
  return <QueryView query={announcement}>{(data) => <AnnouncementForm announcement={data} />}</QueryView>;
}
