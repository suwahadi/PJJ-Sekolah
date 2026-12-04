package questionbank_test

import (
	"testing"

	"pjj/internal/modules/questionbank"
)

func TestParseIndonesianFormat(t *testing.T) {
	text := `1. Hasil dari 2 + 3 adalah
A. 4
*B. 5
C. 6
Kesulitan: mudah
Tag: penjumlahan, Bilangan
Bobot: 2
Pembahasan: 2 ditambah 3
sama dengan 5.

2) Jelaskan pengertian pecahan.
Tipe: esai
Tingkat: sulit

3. Ibu kota Indonesia adalah
A) Bandung
B) Jakarta
Kunci: B`
	result := questionbank.Parse(text)
	if len(result.Issues) != 0 {
		t.Fatalf("unexpected issues %+v", result.Issues)
	}
	if len(result.Questions) != 3 {
		t.Fatalf("expected 3 questions, got %d", len(result.Questions))
	}
	first := result.Questions[0]
	if first.Type != questionbank.TypeMCQ || first.Difficulty != questionbank.DifficultyEasy || first.Weight != 2 {
		t.Fatalf("unexpected first question %+v", first)
	}
	if !first.Options[1].IsCorrect || first.Options[0].IsCorrect || len(first.Tags) != 2 || first.Tags[1] != "bilangan" {
		t.Fatalf("options or tags parsed wrong: %+v", first)
	}
	if first.Explanation != "2 ditambah 3\nsama dengan 5." {
		t.Fatalf("multi-line explanation lost: %q", first.Explanation)
	}
	essay := result.Questions[1]
	if essay.Type != questionbank.TypeEssay || essay.Difficulty != questionbank.DifficultyHard || len(essay.Options) != 0 || essay.Weight != 1 {
		t.Fatalf("unexpected essay %+v", essay)
	}
	if third := result.Questions[2]; !third.Options[1].IsCorrect || third.Difficulty != questionbank.DifficultyMedium {
		t.Fatalf("answer key line not applied: %+v", third)
	}
}

func TestParseReportsIssuesWithLines(t *testing.T) {
	text := `Teks liar di awal
1. Soal tanpa kunci
A. satu
B. dua
2. Soal kunci salah
A. satu
B. dua
Kunci: E
Kesulitan: luar biasa`
	result := questionbank.Parse(text)
	codes := map[string]int{}
	for _, issue := range result.Issues {
		codes[issue.Code] = issue.Line
	}
	if codes["questionbank.import_stray_text"] != 1 {
		t.Fatalf("stray text must be reported on line 1: %+v", result.Issues)
	}
	if codes["questionbank.import_unknown_key"] != 8 || codes["questionbank.import_invalid_value"] != 9 {
		t.Fatalf("keyword issues must carry their line: %+v", result.Issues)
	}
	if _, ok := codes["questionbank.correct_option_count"]; !ok {
		t.Fatalf("a question without a correct option must be reported: %+v", result.Issues)
	}
	if empty := questionbank.Parse("   \n\n"); len(empty.Issues) != 1 || empty.Issues[0].Code != "questionbank.import_empty" {
		t.Fatalf("empty input must be reported, got %+v", empty.Issues)
	}
}
