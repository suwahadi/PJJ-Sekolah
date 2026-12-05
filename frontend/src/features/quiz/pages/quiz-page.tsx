import { useNavigate, useParams } from "react-router";

import type { Quiz } from "../../../shared/api/types";
import { errorMessage } from "../../../shared/lib/errors";
import { useRefetchAt } from "../../../shared/hooks/use-refetch-at";
import { formatDateTime, formatNumber } from "../../../shared/lib/format";
import { t } from "../../../shared/lib/i18n";
import { Button } from "../../../shared/ui/button";
import { QueryView, Loading } from "../../../shared/ui/feedback";
import { Icon } from "../../../shared/ui/icon";
import { Chip, PageHeader } from "../../../shared/ui/layout";
import { Alert, Card, CardTitle, Stat } from "../../../shared/ui/surface";
import { useClassroom } from "../../classroom/api/classrooms";
import { useQuiz, useStartAttempt } from "../api/quizzes";
import { QuizPhaseBadge, quizPhase } from "../components/quiz-status";
import { QuizTeacherView } from "../components/quiz-teacher-view";

function Rules({ quiz }: { quiz: Quiz }) {
  const rules = [
    t("quiz.rule_duration", { count: quiz.duration_minutes }),
    t("quiz.rule_attempts", { count: quiz.max_attempts }),
    t("quiz.rule_leave", { count: quiz.anti_cheat.violation_limit }),
    ...(quiz.anti_cheat.require_fullscreen ? [t("quiz.rule_fullscreen")] : []),
    ...(quiz.anti_cheat.block_copy ? [t("quiz.rule_copy")] : []),
    t("quiz.rule_offline"),
  ];
  return (
    <ul className="flex flex-col gap-2.5">
      {rules.map((rule) => (
        <li key={rule} className="flex items-start gap-2.5 text-base leading-relaxed">
          <Icon name="check" className="mt-0.5 size-4 text-ok" />
          {rule}
        </li>
      ))}
    </ul>
  );
}

function StudentQuiz({ quiz }: { quiz: Quiz }) {
  const navigate = useNavigate();
  const start = useStartAttempt(quiz.id);
  const used = quiz.my_attempt_count ?? 0;
  const phase = quizPhase(quiz);
  const begin = () =>
    start.mutate(undefined, { onSuccess: (view) => void navigate(`/attempts/${view.attempt.id}`) });
  const resuming = Boolean(quiz.open_attempt_id);
  const canStart = resuming || used < quiz.max_attempts;
  const label = resuming ? t("quiz.resume") : used === 0 ? t("quiz.start") : t("quiz.start_again");
  return (
    <div className="flex flex-col gap-6">
      <div className="grid grid-cols-2 gap-3">
        <Stat
          label={t("quiz.attempts_used")}
          value={t("quiz.attempts_of", { used, max: quiz.max_attempts })}
        />
        <Stat
          label={t("quiz.best_score_label")}
          value={
            quiz.my_best_score === null || quiz.my_best_score === undefined
              ? t("grade.none")
              : formatNumber(quiz.my_best_score, 1)
          }
        />
      </div>
      <Card className="flex flex-col gap-4 p-5 md:p-6">
        <CardTitle icon="shield">{t("quiz.rules_title")}</CardTitle>
        <Rules quiz={quiz} />
        {start.isError && <Alert tone="danger">{errorMessage(start.error)}</Alert>}
        {phase === "open" && !canStart ? (
          <Alert tone="info">{t("quiz.attempts_exhausted")}</Alert>
        ) : phase === "open" ? (
          <Button
            variant="primary"
            onClick={() =>
              quiz.open_attempt_id ? void navigate(`/attempts/${quiz.open_attempt_id}`) : begin()
            }
            disabled={start.isPending}
            className="w-full sm:w-auto sm:self-start"
          >
            {label}
          </Button>
        ) : (
          <Alert tone="info">
            {phase === "upcoming"
              ? t("quiz.not_open_yet", { date: formatDateTime(quiz.opens_at) })
              : t("quiz.closed_notice")}
          </Alert>
        )}
      </Card>
    </div>
  );
}

export default function QuizPage() {
  const { quizId = "" } = useParams();
  const quiz = useQuiz(quizId);
  useRefetchAt([quiz.data?.opens_at, quiz.data?.closes_at], quiz.refetch);
  const classroom = useClassroom(quiz.data?.classroom_id ?? "");
  return (
    <QueryView query={quiz}>
      {(data) => {
        const room = classroom.data;
        return (
          <div className="flex flex-col gap-6">
            <PageHeader
              crumbs={[
                { label: t("nav.classrooms"), to: "/classrooms" },
                ...(room
                  ? [
                      {
                        label: `${room.subject_name} · ${room.class_name}`,
                        to: `/classrooms/${room.id}/quizzes`,
                      },
                    ]
                  : []),
              ]}
              title={data.title}
              meta={
                <>
                  <QuizPhaseBadge quiz={data} />
                  <Chip icon="calendar">
                    {t("quiz.window", {
                      opens: formatDateTime(data.opens_at),
                      closes: formatDateTime(data.closes_at),
                    })}
                  </Chip>
                  <Chip icon="clock">{t("quiz.minutes", { count: data.duration_minutes })}</Chip>
                </>
              }
            />
            {data.instructions && (
              <Card className="p-5 md:p-6">
                <p className="text-base leading-relaxed whitespace-pre-line">{data.instructions}</p>
              </Card>
            )}
            {!room ? (
              <Loading />
            ) : room.can_manage ? (
              <QuizTeacherView quiz={data} />
            ) : (
              <StudentQuiz quiz={data} />
            )}
          </div>
        );
      }}
    </QueryView>
  );
}
