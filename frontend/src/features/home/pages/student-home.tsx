import { Greeting } from "../components/greeting";
import { LatestAnnouncementsCard, LatestNotificationsCard } from "../components/latest-card";
import { TodayCard } from "../components/today-card";

export default function StudentHome() {
  return (
    <div className="flex flex-col gap-6">
      <Greeting />
      <div className="grid items-start gap-6 lg:grid-cols-2">
        <div className="flex flex-col gap-6">
          <TodayCard showClass={false} />
          <LatestNotificationsCard />
        </div>
        <LatestAnnouncementsCard />
      </div>
    </div>
  );
}
