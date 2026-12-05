import type { Difficulty, QuestionType } from "../../../shared/api/types";
import type { MessageKey } from "../../../shared/lib/i18n";
import type { Tone } from "../../../shared/ui/surface";

export const difficultyLabel: Record<Difficulty, MessageKey> = {
  easy: "question.difficulty_easy",
  medium: "question.difficulty_medium",
  hard: "question.difficulty_hard",
};

export const difficultyTone: Record<Difficulty, Tone> = {
  easy: "ok",
  medium: "warn",
  hard: "danger",
};

export const typeLabel: Record<QuestionType, MessageKey> = {
  mcq: "quiz.type_mcq",
  essay: "quiz.type_essay",
};

export const DIFFICULTIES: Difficulty[] = ["easy", "medium", "hard"];
