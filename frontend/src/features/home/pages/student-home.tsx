import { Greeting } from "../components/greeting";
import { LatestAnnouncementsCard, LatestNotificationsCard } from "../components/latest-card";
import { TodayCard } from "../components/today-card";

export default function StudentHome() {
  return (
    <div className="flex flex-col gap-6">
      <Greeting />
      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,420px)]">
        <div className="flex flex-col gap-6">
          <TodayCard showClass={false} />
          <LatestNotificationsCard />
        </div>
        <LatestAnnouncementsCard />
      </div>
    </div>
  );
}
