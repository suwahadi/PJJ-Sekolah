package sheet

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

const (
	unzipSizeLimit    = 64 << 20
	unzipXMLSizeLimit = 16 << 20
	defaultSheetName  = "Sheet1"
	formulaGuard      = "'"
	formulaStarts     = "=+-@\t\r"
)

var (
	ErrUnsupported = errors.New("sheet: unsupported file format")
	ErrEmpty       = errors.New("sheet: file has no rows")
)

var (
	zipMagic = []byte("PK\x03\x04")
	oleMagic = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}
	utf8BOM  = []byte{0xEF, 0xBB, 0xBF}
)

func Read(data []byte) ([][]string, error) {
	switch {
	case bytes.HasPrefix(data, zipMagic):
		return readXLSX(data)
	case bytes.HasPrefix(data, oleMagic):
		return nil, ErrUnsupported
	default:
		return readCSV(data)
	}
}

func readXLSX(data []byte) ([][]string, error) {
	book, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{
		UnzipSizeLimit: unzipSizeLimit, UnzipXMLSizeLimit: unzipXMLSizeLimit,
	})
	if err != nil {
		return nil, ErrUnsupported
	}
	defer func() { _ = book.Close() }()
	sheets := book.GetSheetList()
	if len(sheets) == 0 {
		return nil, ErrEmpty
	}
	rows, err := book.GetRows(sheets[0])
	if err != nil {
		return nil, ErrUnsupported
	}
	return trimRows(rows)
}

func readCSV(data []byte) ([][]string, error) {
	data = bytes.TrimPrefix(data, utf8BOM)
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, ErrUnsupported
	}
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = detectDelimiter(data)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, ErrUnsupported
	}
	for _, row := range rows {
		for i, cell := range row {
			row[i] = unguard(cell)
		}
	}
	return trimRows(rows)
}

func detectDelimiter(data []byte) rune {
	firstLine, _, _ := bytes.Cut(data, []byte("\n"))
	if bytes.Count(firstLine, []byte(";")) > bytes.Count(firstLine, []byte(",")) {
		return ';'
	}
	return ','
}

func trimRows(rows [][]string) ([][]string, error) {
	out := make([][]string, 0, len(rows))
	for _, row := range rows {
		cells := make([]string, len(row))
		blank := true
		for i, cell := range row {
			cells[i] = strings.TrimSpace(cell)
			if cells[i] != "" {
				blank = false
			}
		}
		if blank {
			cells = nil
		}
		out = append(out, cells)
	}
	for len(out) > 0 && out[len(out)-1] == nil {
		out = out[:len(out)-1]
	}
	if len(out) == 0 {
		return nil, ErrEmpty
	}
	return out, nil
}

func WriteXLSX(w io.Writer, rows [][]string) error {
	values := make([][]any, len(rows))
	for i, row := range rows {
		values[i] = make([]any, len(row))
		for j, value := range row {
			values[i][j] = value
		}
	}
	return WriteValues(w, values)
}

func WriteValues(w io.Writer, rows [][]any) error {
	book := excelize.NewFile()
	defer func() { _ = book.Close() }()
	stream, err := book.NewStreamWriter(defaultSheetName)
	if err != nil {
		return err
	}
	for i, row := range rows {
		cell, err := excelize.CoordinatesToCellName(1, i+1)
		if err != nil {
			return err
		}
		if err := stream.SetRow(cell, row); err != nil {
			return err
		}
	}
	if err := stream.Flush(); err != nil {
		return err
	}
	return book.Write(w)
}

func WriteCSV(w io.Writer, rows [][]string) error {
	if _, err := w.Write(utf8BOM); err != nil {
		return err
	}
	writer := csv.NewWriter(w)
	guarded := make([][]string, len(rows))
	for i, row := range rows {
		guarded[i] = make([]string, len(row))
		for j, cell := range row {
			guarded[i][j] = guard(cell)
		}
	}
	if err := writer.WriteAll(guarded); err != nil {
		return err
	}
	return writer.Error()
}

func startsFormula(value string) bool {
	return value != "" && strings.ContainsRune(formulaStarts, rune(value[0]))
}

func guard(value string) string {
	if !startsFormula(value) {
		return value
	}
	if _, err := strconv.ParseFloat(value, 64); err == nil {
		return value
	}
	return formulaGuard + value
}

func unguard(value string) string {
	if rest, ok := strings.CutPrefix(value, formulaGuard); ok && startsFormula(rest) {
		return rest
	}
	return value
}
