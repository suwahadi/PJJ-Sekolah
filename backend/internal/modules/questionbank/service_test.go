package questionbank_test

import (
	"context"
	"testing"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/questionbank"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

func mcq(body string, correct int, tags ...string) questionbank.Input {
	options := []questionbank.OptionInput{{Body: "A"}, {Body: "B"}, {Body: "C"}}
	options[correct].IsCorrect = true
	return questionbank.Input{Type: questionbank.TypeMCQ, Difficulty: questionbank.DifficultyMedium, Body: body, Weight: 1, Tags: tags, Options: options}
}

func TestQuestionBankAccessAndValidation(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	owner := school.Teacher(t)
	colleague := school.Teacher(t)
	outsider := school.Teacher(t)
	room := school.Room(t, owner, 1)
	school.Room(t, colleague, 0)

	if _, err := env.Questions.Create(ctx, outsider, school.SubjectID, mcq("Soal", 0)); !fault.HasCode(err, fault.ErrForbidden.Code) {
		t.Fatalf("teachers outside the subject must be rejected, got %v", err)
	}
	if _, err := env.Questions.Create(ctx, room.Students[0], school.SubjectID, mcq("Soal", 0)); !fault.HasCode(err, fault.ErrForbidden.Code) {
		t.Fatalf("students must be rejected, got %v", err)
	}
	twoCorrect := mcq("Soal", 0)
	twoCorrect.Options[1].IsCorrect = true
	if _, err := env.Questions.Create(ctx, owner, school.SubjectID, twoCorrect); !fault.HasCode(err, fault.CodeValidation) {
		t.Fatalf("two correct options must be rejected, got %v", err)
	}
	essayWithOptions := mcq("Esai", 0)
	essayWithOptions.Type = questionbank.TypeEssay
	if _, err := env.Questions.Create(ctx, owner, school.SubjectID, essayWithOptions); !fault.HasCode(err, fault.CodeValidation) {
		t.Fatalf("essay with options must be rejected, got %v", err)
	}

	created, err := env.Questions.Create(ctx, owner, school.SubjectID, mcq("Berapa 1+1?", 1, " Aljabar ", "aljabar", "Geometri"))
	if err != nil {
		t.Fatal(err)
	}
	if len(created.Tags) != 2 || created.Tags[0] != "aljabar" || !created.Options[1].IsCorrect || created.OwnerID != owner.UserID {
		t.Fatalf("unexpected question %+v", created)
	}
	if _, err := env.Questions.Get(ctx, outsider, created.ID); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("outsiders must not see the question, got %v", err)
	}
	if _, err := env.Questions.Get(ctx, colleague, created.ID); err != nil {
		t.Fatalf("colleagues teaching the subject can read: %v", err)
	}
	if _, err := env.Questions.Update(ctx, colleague, created.ID, mcq("Ubah", 0)); !fault.HasCode(err, fault.ErrForbidden.Code) {
		t.Fatalf("only the owner or admin can edit, got %v", err)
	}
	updated, err := env.Questions.Update(ctx, env.Admin, created.ID, mcq("Berapa 2+2?", 2))
	if err != nil {
		t.Fatal(err)
	}
	if updated.Body != "Berapa 2+2?" || !updated.Options[2].IsCorrect || len(updated.Options) != 3 {
		t.Fatalf("update failed %+v", updated)
	}

	if _, err := env.Questions.Create(ctx, owner, school.SubjectID, mcq("Luas persegi", 0, "geometri")); err != nil {
		t.Fatal(err)
	}
	tag := "geometri"
	page := database.Page{Limit: 10}
	found, err := env.Questions.List(ctx, colleague, school.SubjectID, questionbank.Filter{Tag: &tag}, page)
	if err != nil || len(found) != 1 || found[0].Body != "Luas persegi" {
		t.Fatalf("tag filter failed: %v %+v", err, found)
	}
	tags, err := env.Questions.Tags(ctx, owner, school.SubjectID)
	if err != nil || len(tags) != 1 || tags[0] != "geometri" {
		t.Fatalf("unexpected tags %v %v", tags, err)
	}

	if err := env.Questions.Delete(ctx, owner, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Questions.Get(ctx, owner, created.ID); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("deleted questions must disappear, got %v", err)
	}
}

func TestImportIsAtomic(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	school.Room(t, teacher, 0)
	page := database.Page{Limit: 50}

	broken := "1. Soal benar\nA. ya\n*B. tidak\n2. Soal rusak\nA. satu\nB. dua"
	result, err := env.Questions.Import(ctx, teacher, school.SubjectID, broken, true)
	if err != nil {
		t.Fatal(err)
	}
	if result.Saved != 0 || len(result.Issues) == 0 {
		t.Fatalf("an import with issues must save nothing: %+v", result)
	}
	valid := "1. Soal satu\nA. ya\n*B. tidak\n2. Jelaskan fotosintesis."
	preview, err := env.Questions.Import(ctx, teacher, school.SubjectID, valid, false)
	if err != nil || preview.Saved != 0 || len(preview.Questions) != 2 {
		t.Fatalf("preview failed: %v %+v", err, preview)
	}
	if listed, _ := env.Questions.List(ctx, teacher, school.SubjectID, questionbank.Filter{}, page); len(listed) != 0 {
		t.Fatalf("preview and failed imports must not save, found %d", len(listed))
	}
	committed, err := env.Questions.Import(ctx, teacher, school.SubjectID, valid, true)
	if err != nil || committed.Saved != 2 {
		t.Fatalf("commit failed: %v %+v", err, committed)
	}
	if listed, _ := env.Questions.List(ctx, teacher, school.SubjectID, questionbank.Filter{}, page); len(listed) != 2 {
		t.Fatalf("expected 2 saved questions, found %d", len(listed))
	}
}
