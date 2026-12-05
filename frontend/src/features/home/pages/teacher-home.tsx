import { Link } from "react-router";

import { t } from "../../../shared/lib/i18n";
import { ButtonLink } from "../../../shared/ui/button";
import { QueryView } from "../../../shared/ui/feedback";
import { Icon } from "../../../shared/ui/icon";
import { Card, CardTitle } from "../../../shared/ui/surface";
import { useMe } from "../../auth/api/auth";
import { useClassrooms } from "../../classroom/api/classrooms";
import { Greeting } from "../components/greeting";
import { LatestAnnouncementsCard, LatestNotificationsCard } from "../components/latest-card";
import { TodayCard } from "../components/today-card";

function MyClassrooms() {
  const classrooms = useClassrooms();
  return (
    <Card className="flex flex-col gap-3 p-5">
      <CardTitle
        icon="book"
        action={
          <Link to="/classrooms" className="text-[15px] font-bold text-brand-text hover:underline">
            {t("ui.see_all")}
          </Link>
        }
      >
        {t("home.my_classrooms")}
      </CardTitle>
      <QueryView query={classrooms}>
        {(items) => {
          const mine = items.filter((room) => room.can_manage);
          if (mine.length === 0) {
            return <p className="text-[15px] text-muted">{t("classroom.empty_title")}</p>;
          }
          return (
            <ul className="grid gap-2 sm:grid-cols-2">
              {mine.map((room) => (
                <li key={room.id}>
                  <Link
                    to={`/classrooms/${room.id}`}
                    className="flex min-h-14 items-center gap-3 rounded-xl border border-line bg-white px-3 py-2 hover:border-line-strong"
                  >
                    <span className="grid size-10 shrink-0 place-items-center rounded-lg bg-brand-soft text-sm font-extrabold text-brand-text">
                      {room.class_name}
                    </span>
                    <span className="min-w-0 flex-1 truncate font-semibold">{room.subject_name}</span>
                    <Icon name="right" className="text-muted" />
                  </Link>
                </li>
              ))}
            </ul>
          );
        }}
      </QueryView>
    </Card>
  );
}

export default function TeacherHome() {
  const me = useMe();
  const homeroom = me.data?.user.homeroom_class_id;
  return (
    <div className="flex flex-col gap-6">
      <Greeting />
      <div className="flex flex-wrap gap-2.5">
        <ButtonLink to="/question-bank" icon="layers">
          {t("nav.question_bank")}
        </ButtonLink>
        <ButtonLink to="/announcements/new" icon="megaphone">
          {t("announcement.create_title")}
        </ButtonLink>
        {homeroom && (
          <ButtonLink to="/homeroom" icon="users">
            {t("nav.homeroom")}
          </ButtonLink>
        )}
      </div>
      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,420px)]">
        <div className="flex flex-col gap-6">
          <TodayCard showClass />
          <MyClassrooms />
        </div>
        <div className="flex flex-col gap-6">
          <LatestNotificationsCard />
          <LatestAnnouncementsCard />
        </div>
      </div>
    </div>
  );
}
