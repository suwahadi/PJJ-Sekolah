package questionbank

import (
	"bytes"
	"errors"
	"strconv"
	"strings"

	"pjj/internal/platform/config"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/httpx"
	"pjj/internal/platform/i18n"
	"pjj/internal/platform/sheet"
)

const (
	FormatXLSX = "xlsx"
	FormatCSV  = "csv"

	columnBody        = "body"
	columnType        = "type"
	columnDifficulty  = "difficulty"
	columnKey         = "key"
	columnWeight      = "weight"
	columnTags        = "tags"
	columnExplanation = "explanation"
	columnHasMedia    = "has_media"
	columnOptionStem  = "option_"
	columnLabelPrefix = "questionbank.column."
	valueYes          = "yes"
	tagSeparator      = ", "
	optionLetters     = "ABCDEF"
	templateFileKey   = "questionbank.export.template_file"
	exportFileKey     = "questionbank.export.file"
	codeExportTooMany = "questionbank.export_too_many"
)

var (
	errSheetUnsupported = fault.New(fault.Invalid, "import.file_unsupported")
	errSheetEmpty       = fault.New(fault.Invalid, "import.file_empty")
	errSheetColumn      = fault.New(fault.Invalid, "import.column_missing")
	errExportTooMany    = fault.New(fault.Invalid, codeExportTooMany)
)

type SheetFile struct {
	FileName    string
	ContentType string
	Body        []byte
}

func optionColumn(index int) string {
	return columnOptionStem + strings.ToLower(optionLetters[index:index+1])
}

func sheetColumns() []string {
	columns := []string{columnBody, columnType, columnDifficulty}
	for i := range config.MaxQuestionOptions {
		columns = append(columns, optionColumn(i))
	}
	return append(columns, columnKey, columnWeight, columnTags, columnExplanation, columnHasMedia)
}

func sheetLabel(key string) string {
	return i18n.T(columnLabelPrefix+key, nil)
}

func sheetHeader() []string {
	columns := sheetColumns()
	header := make([]string, len(columns))
	for i, key := range columns {
		header[i] = sheetLabel(key)
	}
	return header
}

func headerKey(value string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.ReplaceAll(value, "_", " "))), " ")
}

func sheetIndex(header []string) map[string]int {
	index := map[string]int{}
	for position, raw := range header {
		name := headerKey(raw)
		for _, key := range sheetColumns() {
			if _, seen := index[key]; seen {
				continue
			}
			if name == headerKey(key) || name == headerKey(sheetLabel(key)) {
				index[key] = position
			}
		}
	}
	return index
}

func sheetCell(row []string, index map[string]int, key string) string {
	position, ok := index[key]
	if !ok || position >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[position])
}

func ParseSheet(data []byte) (ImportResult, error) {
	rows, err := sheet.Read(data)
	switch {
	case errors.Is(err, sheet.ErrEmpty):
		return ImportResult{}, errSheetEmpty
	case err != nil:
		return ImportResult{}, errSheetUnsupported
	}
	index := sheetIndex(rows[0])
	if _, found := index[columnBody]; !found {
		return ImportResult{}, errSheetColumn.WithParam("column", sheetLabel(columnBody))
	}
	values := vocabulary(valuePrefix, valueAliases)
	var result ImportResult
	number := 0
	for i, raw := range rows[1:] {
		if raw == nil {
			continue
		}
		number++
		in, issues := parseSheetRow(number, i+2, raw, index, values)
		result.Questions = append(result.Questions, in)
		result.Issues = append(result.Issues, issues...)
	}
	if number == 0 {
		return ImportResult{}, errSheetEmpty
	}
	if number > config.MaxImportQuestions {
		result.Issues = append(result.Issues, ImportIssue{Code: codeImportTooMany, Params: map[string]any{"max": config.MaxImportQuestions}})
	}
	return result, nil
}

func parseSheetRow(number, line int, raw []string, index map[string]int, values map[string]string) (Input, []ImportIssue) {
	d := &draft{number: number, line: line, input: Input{
		Body: sheetCell(raw, index, columnBody), Explanation: sheetCell(raw, index, columnExplanation),
		Difficulty: DifficultyMedium, Weight: 1,
	}}
	letters := map[byte]int{}
	for i := range config.MaxQuestionOptions {
		if body := sheetCell(raw, index, optionColumn(i)); body != "" {
			letters[optionLetters[i]] = len(d.input.Options)
			d.input.Options = append(d.input.Options, OptionInput{Body: body})
		}
	}
	if value := sheetCell(raw, index, columnType); value != "" {
		applyKeyword(d, line, fieldType, value, values)
	}
	if value := sheetCell(raw, index, columnDifficulty); value != "" {
		applyKeyword(d, line, fieldDifficulty, value, values)
	}
	if value := sheetCell(raw, index, columnWeight); value != "" {
		applyKeyword(d, line, fieldWeight, value, values)
	}
	if value := sheetCell(raw, index, columnTags); value != "" {
		d.input.Tags = strings.Split(value, ",")
	}
	if value := sheetCell(raw, index, columnKey); value != "" {
		applySheetKey(d, line, value, letters)
	}
	d.finish()
	return d.input, d.issues
}

func applySheetKey(d *draft, line int, value string, letters map[byte]int) {
	if !keyLetter.MatchString(value) {
		d.issue(line, fieldKey, codeImportValue, map[string]any{"value": value})
		return
	}
	target, ok := letters[strings.ToUpper(value)[0]]
	if !ok {
		d.issue(line, fieldKey, codeImportUnknownKey, map[string]any{"value": value})
		return
	}
	for i := range d.input.Options {
		d.input.Options[i].IsCorrect = i == target
	}
}

func firstWord(key, fallback string) string {
	if !i18n.Has(key) {
		return fallback
	}
	word, _, _ := strings.Cut(i18n.T(key, nil), "|")
	return strings.TrimSpace(word)
}

func sheetRow(q Question) []string {
	row := []string{q.Body, firstWord(valuePrefix+q.Type, q.Type), firstWord(valuePrefix+q.Difficulty, q.Difficulty)}
	key := ""
	for i := range config.MaxQuestionOptions {
		if i >= len(q.Options) {
			row = append(row, "")
			continue
		}
		row = append(row, q.Options[i].Body)
		if q.Options[i].IsCorrect {
			key = optionLetters[i : i+1]
		}
	}
	media := ""
	if len(q.FileIDs()) > 0 {
		media = firstWord(valuePrefix+valueYes, valueYes)
	}
	return append(row, key, strconv.Itoa(q.Weight), strings.Join(q.Tags, tagSeparator), q.Explanation, media)
}

func writeSheet(format, nameKey string, rows [][]string) (SheetFile, error) {
	var buf bytes.Buffer
	base := i18n.T(nameKey, nil)
	if format == FormatCSV {
		if err := sheet.WriteCSV(&buf, rows); err != nil {
			return SheetFile{}, err
		}
		return SheetFile{FileName: base + "." + FormatCSV, ContentType: httpx.ContentTypeCSV, Body: buf.Bytes()}, nil
	}
	if err := sheet.WriteXLSX(&buf, rows); err != nil {
		return SheetFile{}, err
	}
	return SheetFile{FileName: base + "." + FormatXLSX, ContentType: httpx.ContentTypeXLSX, Body: buf.Bytes()}, nil
}
