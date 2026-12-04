package pdf_test

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
	"testing"

	"pjj/internal/platform/pdf"
)

func TestDocumentRendersPagesAndImages(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var logo bytes.Buffer
	if err := jpeg.Encode(&logo, img, nil); err != nil {
		t.Fatal(err)
	}
	doc := pdf.New(pdf.Landscape)
	doc.SetFooter("Leger")
	doc.DrawLetterhead(pdf.Letterhead{Logo: logo.Bytes(), Lines: []string{"SMP Negeri (1)", "Jl. Merdeka – Jakarta"}})
	rows := make([][]string, 120)
	for i := range rows {
		rows[i] = []string{"Siswa dengan nama yang sangat panjang sekali sehingga harus dipotong", "90,5"}
	}
	doc.Table([]pdf.Column{{Title: "Nama", Width: 3}, {Title: "Nilai", Width: 1, Align: pdf.Right}}, rows, 9)
	var out bytes.Buffer
	if err := doc.Write(&out); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if !strings.HasPrefix(text, "%PDF-1.4") || !strings.HasSuffix(text, "%%EOF\n") {
		t.Fatal("missing PDF header or trailer")
	}
	if strings.Count(text, "/Type /Page ") < 3 || !strings.Contains(text, "/Subtype /Image /Width 4 /Height 2") {
		t.Fatalf("expected several pages and the logo image")
	}
	if !strings.Contains(text, "/Count ") || !strings.Contains(text, "startxref") {
		t.Fatal("missing page tree or xref")
	}
}

func TestFitTruncatesWithEllipsis(t *testing.T) {
	doc := pdf.New(pdf.Portrait)
	long := strings.Repeat("W", 50)
	fitted := doc.Fit(long, 10, false, 100)
	if !strings.HasSuffix(fitted, "…") || doc.TextWidth(fitted, 10, false) > 100 {
		t.Fatalf("text not truncated: %q", fitted)
	}
	if doc.Fit("abc", 10, true, 100) != "abc" {
		t.Fatal("short text must be kept")
	}
}
