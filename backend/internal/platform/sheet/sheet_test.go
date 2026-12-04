package sheet_test

import (
	"bytes"
	"errors"
	"testing"

	"pjj/internal/platform/sheet"
)

func TestReadCSVWithSemicolonAndBOM(t *testing.T) {
	rows, err := sheet.Read([]byte("\xEF\xBB\xBFnisn;full_name\n 0012345678 ;Siti Aminah\n\n;\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[1][0] != "0012345678" || rows[1][1] != "Siti Aminah" {
		t.Fatalf("unexpected rows %q", rows)
	}
}

func TestXLSXRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	if err := sheet.WriteXLSX(&buf, [][]string{{"nip", "full_name"}, {"19800101", "Budi"}}); err != nil {
		t.Fatal(err)
	}
	rows, err := sheet.Read(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[1][0] != "19800101" {
		t.Fatalf("unexpected rows %q", rows)
	}
}

func TestRejectsBinaryAndEmpty(t *testing.T) {
	if _, err := sheet.Read([]byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1, 0}); !errors.Is(err, sheet.ErrUnsupported) {
		t.Fatalf("expected unsupported, got %v", err)
	}
	if _, err := sheet.Read([]byte("\n\n")); !errors.Is(err, sheet.ErrEmpty) {
		t.Fatalf("expected empty, got %v", err)
	}
}
