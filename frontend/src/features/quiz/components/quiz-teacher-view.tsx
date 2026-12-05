import type { Quiz } from "../../../shared/api/types";
import { t } from "../../../shared/lib/i18n";
import { Stat } from "../../../shared/ui/surface";

export function QuizTeacherView({ quiz }: { quiz: Quiz }) {
  return <Stat label={t("quiz.attempt_count_label")} value={quiz.attempt_count ?? 0} />;
}
