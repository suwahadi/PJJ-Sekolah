package questionbank_test

import (
	"context"
	"strings"
	"testing"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/questionbank"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/sheet"
)

func TestParseSheetRows(t *testing.T) {
	csv := strings.Join([]string{
		"Soal;Tipe;Kesulitan;Pilihan A;Pilihan B;Pilihan C;Pilihan D;Pilihan E;Pilihan F;Kunci;Bobot;Tag;Pembahasan;Ada Media",
		"Hasil 2 + 3?;pg;mudah;4;5;6;;;;B;2;aljabar, dasar;2 + 3 = 5;",
		"Jelaskan fotosintesis.;;sulit;;;;;;;;;biologi;;",
		"Kunci salah;;;satu;dua;;;;;D;;;;",
		"Nilai aneh;esai;sangat;;;;;;;;x;;;",
		";pg;;a;b;;;;;A;;;;",
	}, "\n")
	result, err := questionbank.ParseSheet([]byte(csv))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Questions) != 5 {
		t.Fatalf("expected 5 questions, got %d", len(result.Questions))
	}
	first := result.Questions[0]
	if first.Type != questionbank.TypeMCQ || first.Difficulty != questionbank.DifficultyEasy || first.Weight != 2 ||
		len(first.Options) != 3 || !first.Options[1].IsCorrect || len(first.Tags) != 2 || first.Explanation != "2 + 3 = 5" {
		t.Fatalf("unexpected first question %+v", first)
	}
	essay := result.Questions[1]
	if essay.Type != questionbank.TypeEssay || essay.Difficulty != questionbank.DifficultyHard || essay.Weight != 1 {
		t.Fatalf("unexpected essay %+v", essay)
	}
	lines := map[int][]string{}
	for _, issue := range result.Issues {
		lines[issue.Line] = append(lines[issue.Line], issue.Field)
		if issue.Number != issue.Line-1 {
			t.Fatalf("issue number must be the question ordinal: %+v", issue)
		}
	}
	if len(lines[2]) != 0 || len(lines[3]) != 0 {
		t.Fatalf("valid rows must have no issues: %+v", result.Issues)
	}
	if !strings.Contains(strings.Join(lines[4], ","), "key") {
		t.Fatalf("unknown key letter must be reported on row 4: %+v", lines[4])
	}
	if joined := strings.Join(lines[5], ","); !strings.Contains(joined, "difficulty") || !strings.Contains(joined, "weight") {
		t.Fatalf("bad difficulty and weight must be reported on row 5: %+v", lines[5])
	}
	if !strings.Contains(strings.Join(lines[6], ","), "body") {
		t.Fatalf("missing body must be reported on row 6: %+v", lines[6])
	}
}

func TestParseSheetRejectsBadFiles(t *testing.T) {
	if _, err := questionbank.ParseSheet([]byte("Tipe;Kunci\npg;A\n")); !fault.HasCode(err, "import.column_missing") {
		t.Fatalf("missing body column must be rejected, got %v", err)
	}
	if _, err := questionbank.ParseSheet([]byte("Soal\n\n")); !fault.HasCode(err, "import.file_empty") {
		t.Fatalf("file without rows must be rejected, got %v", err)
	}
	if _, err := questionbank.ParseSheet([]byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1, 0}); !fault.HasCode(err, "import.file_unsupported") {
		t.Fatalf("legacy binary files must be rejected, got %v", err)
	}
}

func TestSheetExportRoundTrip(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	colleague := school.Teacher(t)
	outsider := school.Teacher(t)
	school.Room(t, teacher, 0)
	school.Room(t, colleague, 0)
	page := database.Page{Limit: 50}

	if _, err := env.Questions.Create(ctx, teacher, school.SubjectID, mcq("-8 + 5 = ?", 2, "bilangan")); err != nil {
		t.Fatal(err)
	}
	essay := questionbank.Input{Type: questionbank.TypeEssay, Difficulty: questionbank.DifficultyHard, Body: "Jelaskan\nlangkahnya.", Weight: 3, Explanation: "Uraikan."}
	if _, err := env.Questions.Create(ctx, colleague, school.SubjectID, essay); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Questions.Export(ctx, outsider, school.SubjectID, questionbank.Filter{}, questionbank.FormatXLSX); !fault.HasCode(err, fault.ErrForbidden.Code) {
		t.Fatalf("teachers outside the subject must not export, got %v", err)
	}
	essayOnly := questionbank.TypeEssay
	filtered, err := env.Questions.Export(ctx, teacher, school.SubjectID, questionbank.Filter{Type: &essayOnly}, questionbank.FormatXLSX)
	if err != nil {
		t.Fatal(err)
	}
	if rows, _ := sheet.Read(filtered.Body); len(rows) != 2 {
		t.Fatalf("export must follow filters, got %d rows", len(rows))
	}

	for _, format := range []string{questionbank.FormatXLSX, questionbank.FormatCSV} {
		file, err := env.Questions.Export(ctx, teacher, school.SubjectID, questionbank.Filter{}, format)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(file.FileName, "."+format) {
			t.Fatalf("unexpected file name %q", file.FileName)
		}
		parsed, err := questionbank.ParseSheet(file.Body)
		if err != nil {
			t.Fatal(err)
		}
		if len(parsed.Issues) != 0 || len(parsed.Questions) != 2 {
			t.Fatalf("%s export must import cleanly: %+v", format, parsed)
		}
		byBody := map[string]questionbank.Input{}
		for _, question := range parsed.Questions {
			byBody[question.Body] = question
		}
		mc, ok := byBody["-8 + 5 = ?"]
		if !ok || mc.Type != questionbank.TypeMCQ || len(mc.Options) != 3 || !mc.Options[2].IsCorrect || len(mc.Tags) != 1 {
			t.Fatalf("%s: multiple choice question changed: %+v", format, byBody)
		}
		long, ok := byBody["Jelaskan\nlangkahnya."]
		if !ok || long.Type != questionbank.TypeEssay || long.Weight != 3 || long.Difficulty != questionbank.DifficultyHard || long.Explanation != "Uraikan." {
			t.Fatalf("%s: essay question changed: %+v", format, byBody)
		}
	}

	template, err := env.Questions.Template(ctx, teacher, school.SubjectID, questionbank.FormatXLSX)
	if err != nil {
		t.Fatal(err)
	}
	header, err := sheet.Read(template.Body)
	if err != nil || len(header) != 1 {
		t.Fatalf("template must contain only the header, got %v %v", header, err)
	}
	upload := strings.Join(header[0], ",") + "\nIbu kota Indonesia?,pg,mudah,Jakarta,Bandung,,,,,A,,,,\n"
	preview, err := env.Questions.ImportSheet(ctx, teacher, school.SubjectID, []byte(upload), false)
	if err != nil || preview.Saved != 0 || len(preview.Issues) != 0 {
		t.Fatalf("preview failed: %v %+v", err, preview)
	}
	committed, err := env.Questions.ImportSheet(ctx, teacher, school.SubjectID, []byte(upload), true)
	if err != nil || committed.Saved != 1 {
		t.Fatalf("commit failed: %v %+v", err, committed)
	}
	if listed, _ := env.Questions.List(ctx, teacher, school.SubjectID, questionbank.Filter{}, page); len(listed) != 3 {
		t.Fatalf("expected 3 questions after import, found %d", len(listed))
	}
}
