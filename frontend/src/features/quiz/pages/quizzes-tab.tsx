import { Link } from "react-router";

import type { Quiz } from "../../../shared/api/types";
import { formatDateTime } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { EmptyState, QueryView } from "../../../shared/ui/feedback";
import { Icon } from "../../../shared/ui/icon";
import { Card } from "../../../shared/ui/surface";
import { useClassroomContext } from "../../classroom/components/classroom-context";
import { useQuizzes } from "../api/quizzes";
import { QuizPhaseBadge, StudentQuizBadge, quizPhase } from "../components/quiz-status";
import { CreateBar } from "../../classroom/components/create-bar";

const phaseOrder = { open: 0, upcoming: 1, draft: 2, closed: 3 } as const;

function QuizRow({ quiz, manage }: { quiz: Quiz; manage: boolean }) {
  return (
    <Link to={`/quizzes/${quiz.id}`} className="group block rounded-2xl">
      <Card className="flex items-start gap-4 px-4 py-4 transition-colors group-hover:border-line-strong sm:items-center md:px-5">
        <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-brand-soft text-brand-text">
          <Icon name="quiz" />
        </span>
        <div className="min-w-0 flex-1">
          <p className="text-[17px] leading-snug font-bold text-brand-text">{quiz.title}</p>
          <p className="mt-1 text-sm text-muted">
            {t("quiz.window", {
              opens: formatDateTime(quiz.opens_at),
              closes: formatDateTime(quiz.closes_at),
            })}{" "}
            · {t("quiz.minutes", { count: quiz.duration_minutes })}
          </p>
          <div className="mt-2 sm:hidden">
            {manage ? <QuizPhaseBadge quiz={quiz} /> : <StudentQuizBadge quiz={quiz} />}
          </div>
        </div>
        <div className="hidden shrink-0 sm:block">
          {manage ? <QuizPhaseBadge quiz={quiz} /> : <StudentQuizBadge quiz={quiz} />}
        </div>
      </Card>
    </Link>
  );
}

export default function QuizzesTab() {
  const { classroom } = useClassroomContext();
  const quizzes = useQuizzes(classroom.id);
  return (
    <section aria-label={t("classroom.tab_quizzes")} className="flex flex-col gap-3">
      {classroom.can_manage && (
        <CreateBar to={`/classrooms/${classroom.id}/quizzes/new`} label={t("quiz.create_title")} />
      )}
      <QueryView query={quizzes}>
        {(items) =>
          items.length === 0 ? (
            <EmptyState icon="quiz" title={t("quiz.empty_title")} />
          ) : (
            [...items]
              .sort(
                (a, b) =>
                  phaseOrder[quizPhase(a)] - phaseOrder[quizPhase(b)] || b.opens_at.localeCompare(a.opens_at),
              )
              .map((quiz) => <QuizRow key={quiz.id} quiz={quiz} manage={classroom.can_manage} />)
          )
        }
      </QueryView>
    </section>
  );
}
