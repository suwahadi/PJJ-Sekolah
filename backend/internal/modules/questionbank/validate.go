package questionbank

import (
	"slices"
	"strings"
	"unicode/utf8"

	"pjj/internal/platform/config"
	"pjj/internal/platform/fault"
)

func normalizeTags(raw []string) ([]string, bool) {
	tags := make([]string, 0, len(raw))
	for _, tag := range raw {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" {
			continue
		}
		if utf8.RuneCountInString(tag) > config.MaxTagLen {
			return nil, false
		}
		if !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	return tags, len(tags) <= config.MaxQuestionTags
}

func normalize(in Input) (Input, *fault.Fields) {
	var fields fault.Fields
	in.Body = strings.TrimSpace(in.Body)
	in.Explanation = strings.TrimSpace(in.Explanation)
	fields.Text("body", in.Body, true, config.MaxRichTextLen)
	fields.Text("explanation", in.Explanation, false, config.MaxRichTextLen)
	fields.Check(in.Type == TypeMCQ || in.Type == TypeEssay, "type", codeType)
	fields.Check(ValidDifficulty(in.Difficulty), "difficulty", codeDifficulty)
	if in.Weight < 1 || in.Weight > config.MaxQuestionWeight {
		fields.AddWith("weight", fault.CodeOutOfRange, map[string]any{"min": 1, "max": config.MaxQuestionWeight})
	}
	tags, ok := normalizeTags(in.Tags)
	if !ok {
		fields.AddWith("tags", codeTag, map[string]any{"max": config.MaxQuestionTags, "length": config.MaxTagLen})
	}
	in.Tags = tags
	switch in.Type {
	case TypeEssay:
		fields.Check(len(in.Options) == 0, "options", codeEssayOptions)
	case TypeMCQ:
		correct := 0
		for i := range in.Options {
			in.Options[i].Body = strings.TrimSpace(in.Options[i].Body)
			if in.Options[i].Body == "" && in.Options[i].MediaFileID == nil {
				fields.Add("options", codeOptionBody)
			}
			fields.Text("options", in.Options[i].Body, false, config.MaxRichTextLen)
			if in.Options[i].IsCorrect {
				correct++
			}
		}
		if len(in.Options) < config.MinQuestionOptions || len(in.Options) > config.MaxQuestionOptions {
			fields.AddWith("options", codeOptionCount, map[string]any{"min": config.MinQuestionOptions, "max": config.MaxQuestionOptions})
		}
		fields.Check(correct == 1, "options", codeCorrectOption)
	}
	return in, &fields
}
