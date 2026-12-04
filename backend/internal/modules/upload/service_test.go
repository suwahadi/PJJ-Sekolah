package upload_test

import (
	"archive/zip"
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/google/uuid"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/upload"
	"pjj/internal/platform/fault"
)

func pngBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	for x := range 40 {
		img.Set(x, x%30, color.RGBA{R: 200, A: 255})
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func docxBytes(t *testing.T, withMacro bool) []byte {
	t.Helper()
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	entries := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"></Types>`,
		"word/document.xml":   `<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"/>`,
	}
	if withMacro {
		entries["word/vbaProject.bin"] = "macro"
	}
	for _, name := range []string{"[Content_Types].xml", "word/document.xml", "word/vbaProject.bin"} {
		body, ok := entries[name]
		if !ok {
			continue
		}
		w, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestUploadPipeline(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room := school.Room(t, teacher, 1)
	student := room.Students[0]

	image, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "foto kelas.PNG", bytes.NewReader(pngBytes(t)))
	if err != nil {
		t.Fatal(err)
	}
	if image.Extension != "webp" || image.Mime != "image/webp" || image.OriginalName != "foto kelas.webp" || !env.Files.Has(image.ObjectKey) {
		t.Fatalf("image must be re-encoded to webp, got %+v", image)
	}

	if _, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "nilai.pdf", bytes.NewReader(pngBytes(t))); !fault.HasCode(err, "upload.type_mismatch") {
		t.Fatalf("expected type mismatch, got %v", err)
	}
	if _, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "tugas.docx", bytes.NewReader(docxBytes(t, true))); !fault.HasCode(err, "upload.macro_rejected") {
		t.Fatalf("expected macro rejection, got %v", err)
	}
	if _, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "tugas.docm", bytes.NewReader(docxBytes(t, false))); !fault.HasCode(err, "upload.macro_rejected") {
		t.Fatalf("expected macro extension rejection, got %v", err)
	}
	if _, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "skrip.exe", bytes.NewReader([]byte("MZ"))); !fault.HasCode(err, "upload.type_not_allowed") {
		t.Fatalf("expected type not allowed, got %v", err)
	}
	doc, err := env.Uploads.Upload(ctx, teacher, upload.PurposeMaterial, "modul.docx", bytes.NewReader(docxBytes(t, false)))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Extension != "docx" || len(doc.SHA256) != 64 {
		t.Fatalf("unexpected document %+v", doc)
	}

	if _, err := env.Uploads.Upload(ctx, student, upload.PurposeMaterial, "x.png", bytes.NewReader(pngBytes(t))); !fault.HasCode(err, fault.ErrForbidden.Code) {
		t.Fatalf("students must not upload material files, got %v", err)
	}
	if _, err := env.Uploads.Claim(ctx, school.Teacher(t), upload.PurposeMaterial, []uuid.UUID{doc.ID}); !fault.HasCode(err, "upload.file_unavailable") {
		t.Fatalf("another teacher must not claim an unattached file, got %v", err)
	}
	if _, err := env.Uploads.DownloadURL(ctx, student, doc.ID, false); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("student must not download an unattached file, got %v", err)
	}

	env.Clock.Advance(25 * time.Hour)
	purged, err := env.Uploads.PurgeOrphans(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if purged != 2 || env.Files.Has(doc.ObjectKey) {
		t.Fatalf("expected orphan files purged, got %d", purged)
	}
}
