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

func TestCSVGuardsFormulasAndRoundTrips(t *testing.T) {
	var buf bytes.Buffer
	cells := []string{"=SUM(A1)", "-8 + 5 adalah", "-3", "@user", "biasa"}
	if err := sheet.WriteCSV(&buf, [][]string{{"a", "b", "c", "d", "e"}, cells}); err != nil {
		t.Fatal(err)
	}
	written := buf.String()
	for _, guarded := range []string{"'=SUM(A1)", "'-8 + 5 adalah", "'@user"} {
		if !bytes.Contains([]byte(written), []byte(guarded)) {
			t.Fatalf("expected %q to be guarded in %q", guarded, written)
		}
	}
	if bytes.Contains([]byte(written), []byte("'-3")) {
		t.Fatalf("plain numbers must not be guarded: %q", written)
	}
	rows, err := sheet.Read(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	for i, cell := range cells {
		if rows[1][i] != cell {
			t.Fatalf("cell %d: expected %q, got %q", i, cell, rows[1][i])
		}
	}
}
