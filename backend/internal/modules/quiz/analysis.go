package quiz

import (
	"context"
	"math"
	"sort"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
)

type questionTally struct {
	stat        QuestionStat
	optionIndex map[uuid.UUID]int
	correctBy   map[uuid.UUID]bool
	points      float64
	graded      int
}

func (s *Service) Analysis(ctx context.Context, actor access.Actor, quizID uuid.UUID) ([]QuestionStat, error) {
	if _, _, err := s.load(ctx, actor, quizID, true); err != nil {
		return nil, err
	}
	rows, err := s.repo.AnalysisRows(ctx, quizID)
	if err != nil {
		return nil, err
	}
	return analyze(rows), nil
}

func analyze(rows []analysisRow) []QuestionStat {
	scores := map[uuid.UUID]float64{}
	tallies := map[uuid.UUID]*questionTally{}
	var order []uuid.UUID
	for _, row := range rows {
		scores[row.attemptID] = row.attemptScore
		tally, ok := tallies[row.questionID]
		if !ok {
			tally = &questionTally{
				stat:        QuestionStat{QuestionID: row.questionID, Type: row.snapshot.Type, Body: row.snapshot.Body, MaxPoints: row.maxPoints},
				optionIndex: map[uuid.UUID]int{},
				correctBy:   map[uuid.UUID]bool{},
			}
			for _, option := range row.snapshot.Options {
				tally.optionIndex[option.ID] = len(tally.stat.Options)
				tally.stat.Options = append(tally.stat.Options, OptionStat{OptionID: option.ID, Body: option.Body, Correct: option.Correct})
			}
			tallies[row.questionID] = tally
			order = append(order, row.questionID)
		}
		tally.stat.Responses++
		if row.optionID != nil {
			if index, ok := tally.optionIndex[*row.optionID]; ok {
				tally.stat.Options[index].Count++
			}
		}
		if row.answerScore != nil {
			tally.points += *row.answerScore
			tally.graded++
			tally.correctBy[row.attemptID] = *row.answerScore >= float64(row.maxPoints)
		} else {
			tally.correctBy[row.attemptID] = false
		}
	}
	upper, lower := groups(scores)
	out := make([]QuestionStat, len(order))
	for i, id := range order {
		tally := tallies[id]
		stat := tally.stat
		if stat.Responses > 0 {
			correct := 0
			for _, ok := range tally.correctBy {
				if ok {
					correct++
				}
			}
			percent := database.RoundScore(float64(correct) / float64(stat.Responses) * 100)
			stat.CorrectPercent = &percent
			stat.AveragePoints = database.RoundScore(tally.points / float64(stat.Responses))
		}
		if len(upper) > 0 {
			d := database.RoundScore((share(tally.correctBy, upper) - share(tally.correctBy, lower)))
			stat.Discrimination = &d
		}
		out[i] = stat
	}
	return out
}

func groups(scores map[uuid.UUID]float64) (upper, lower []uuid.UUID) {
	ids := make([]uuid.UUID, 0, len(scores))
	for id := range scores {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if scores[ids[i]] == scores[ids[j]] {
			return ids[i].String() < ids[j].String()
		}
		return scores[ids[i]] > scores[ids[j]]
	})
	size := int(math.Round(float64(len(ids)) * config.DiscriminationGroupPct / 100))
	if size == 0 || len(ids) < 2 {
		return nil, nil
	}
	return ids[:size], ids[len(ids)-size:]
}

func share(correctBy map[uuid.UUID]bool, group []uuid.UUID) float64 {
	correct := 0
	for _, id := range group {
		if correctBy[id] {
			correct++
		}
	}
	return float64(correct) / float64(len(group))
}
