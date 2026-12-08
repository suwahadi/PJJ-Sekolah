package questionbank

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"pjj/internal/platform/config"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/i18n"
)

const (
	keywordPrefix = "questionbank.keyword."
	valuePrefix   = "questionbank.value."

	fieldType        = "type"
	fieldDifficulty  = "difficulty"
	fieldTags        = "tags"
	fieldWeight      = "weight"
	fieldKey         = "key"
	fieldExplanation = "explanation"

	codeImportEmpty      = "questionbank.import_empty"
	codeImportStray      = "questionbank.import_stray_text"
	codeImportTooMany    = "questionbank.import_too_many"
	codeImportUnknownKey = "questionbank.import_unknown_key"
	codeImportValue      = "questionbank.import_invalid_value"
)

var (
	questionLine = regexp.MustCompile(`^(\d{1,4})[.)]\s+(.*)$`)
	optionLine   = regexp.MustCompile(`^(\*?)\s*([A-Fa-f])[.)]\s+(.*)$`)
	keywordLine  = regexp.MustCompile(`^(\pL+)\s*:\s*(.*)$`)
	keyLetter    = regexp.MustCompile(`^[A-Fa-f]$`)

	keywordAliases = map[string][]string{
		fieldType:        {"type"},
		fieldDifficulty:  {"difficulty", "level"},
		fieldTags:        {"tags", "tag"},
		fieldWeight:      {"weight", "points"},
		fieldKey:         {"key", "answer"},
		fieldExplanation: {"explanation"},
	}
	valueAliases = map[string][]string{
		TypeMCQ:          {"mcq"},
		TypeEssay:        {"essay"},
		DifficultyEasy:   {"easy"},
		DifficultyMedium: {"medium"},
		DifficultyHard:   {"hard"},
	}
)

func vocabulary(prefix string, aliases map[string][]string) map[string]string {
	out := map[string]string{}
	for canonical, words := range aliases {
		for _, word := range words {
			out[word] = canonical
		}
		if !i18n.Has(prefix + canonical) {
			continue
		}
		for _, word := range strings.Split(i18n.T(prefix+canonical, nil), "|") {
			if word = strings.ToLower(strings.TrimSpace(word)); word != "" {
				out[word] = canonical
			}
		}
	}
	return out
}

type draft struct {
	number      int
	line        int
	input       Input
	explicitTyp bool
	issues      []ImportIssue
	inExplain   bool
}

func (d *draft) issue(line int, field, code string, params map[string]any) {
	d.issues = append(d.issues, ImportIssue{Number: d.number, Line: line, Field: field, Code: code, Params: params})
}

func (d *draft) appendText(text string) {
	switch {
	case d.inExplain:
		d.input.Explanation += "\n" + text
	case len(d.input.Options) > 0:
		last := &d.input.Options[len(d.input.Options)-1]
		last.Body += "\n" + text
	default:
		d.input.Body += "\n" + text
	}
}

func (d *draft) finish() {
	if !d.explicitTyp {
		d.input.Type = TypeEssay
		if len(d.input.Options) > 0 {
			d.input.Type = TypeMCQ
		}
	}
	normalized, fields := normalize(d.input)
	d.input = normalized
	invalid, ok := fault.As(fields.Err())
	if !ok {
		return
	}
	names := make([]string, 0, len(invalid.Fields))
	for name := range invalid.Fields {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		d.issue(d.line, name, invalid.Fields[name], invalid.ParamsFor(name))
	}
}

func Parse(text string) ImportResult {
	keywords := vocabulary(keywordPrefix, keywordAliases)
	values := vocabulary(valuePrefix, valueAliases)
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var drafts []*draft
	var result ImportResult
	var current *draft
	for index, raw := range lines {
		lineNo := index + 1
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if match := questionLine.FindStringSubmatch(line); match != nil {
			number, _ := strconv.Atoi(match[1])
			current = &draft{number: number, line: lineNo, input: Input{Body: match[2], Difficulty: DifficultyMedium, Weight: 1}}
			drafts = append(drafts, current)
			continue
		}
		if current == nil {
			result.Issues = append(result.Issues, ImportIssue{Line: lineNo, Code: codeImportStray})
			continue
		}
		if match := optionLine.FindStringSubmatch(line); match != nil && !current.inExplain {
			current.input.Options = append(current.input.Options, OptionInput{Body: match[3], IsCorrect: match[1] == "*"})
			continue
		}
		if match := keywordLine.FindStringSubmatch(line); match != nil {
			if field, ok := keywords[strings.ToLower(match[1])]; ok {
				current.inExplain = false
				applyKeyword(current, lineNo, field, strings.TrimSpace(match[2]), values)
				continue
			}
		}
		current.appendText(line)
	}
	if len(drafts) == 0 && len(result.Issues) == 0 {
		result.Issues = append(result.Issues, ImportIssue{Code: codeImportEmpty})
	}
	if len(drafts) > config.MaxImportQuestions {
		result.Issues = append(result.Issues, ImportIssue{Code: codeImportTooMany, Params: map[string]any{"max": config.MaxImportQuestions}})
	}
	for _, d := range drafts {
		d.finish()
		result.Questions = append(result.Questions, d.input)
		result.Issues = append(result.Issues, d.issues...)
	}
	return result
}

func applyKeyword(d *draft, line int, field, value string, values map[string]string) {
	switch field {
	case fieldType:
		canonical, ok := values[strings.ToLower(value)]
		if !ok || (canonical != TypeMCQ && canonical != TypeEssay) {
			d.issue(line, fieldType, codeImportValue, map[string]any{"value": value})
			return
		}
		d.input.Type, d.explicitTyp = canonical, true
	case fieldDifficulty:
		canonical, ok := values[strings.ToLower(value)]
		if !ok || !ValidDifficulty(canonical) {
			d.issue(line, fieldDifficulty, codeImportValue, map[string]any{"value": value})
			return
		}
		d.input.Difficulty = canonical
	case fieldTags:
		d.input.Tags = strings.Split(value, ",")
	case fieldWeight:
		weight, err := strconv.Atoi(value)
		if err != nil {
			d.issue(line, fieldWeight, codeImportValue, map[string]any{"value": value})
			return
		}
		d.input.Weight = weight
	case fieldKey:
		if !keyLetter.MatchString(value) {
			d.issue(line, fieldKey, codeImportValue, map[string]any{"value": value})
			return
		}
		target := int(strings.ToUpper(value)[0] - 'A')
		if target >= len(d.input.Options) {
			d.issue(line, fieldKey, codeImportUnknownKey, map[string]any{"value": value})
			return
		}
		for i := range d.input.Options {
			d.input.Options[i].IsCorrect = i == target
		}
	case fieldExplanation:
		d.input.Explanation = value
		d.inExplain = true
	}
}
