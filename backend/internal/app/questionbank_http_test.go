package app_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	"pjj/internal/app/apptest"
	"pjj/internal/platform/sheet"
)

func uploadSheet(t *testing.T, c *client, path, name string, content []byte) reply {
	t.Helper()
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write(content)
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	return c.do(http.MethodPost, path, form.FormDataContentType(), &buf)
}

func TestQuestionSheetImportExportOverHTTP(t *testing.T) {
	env := apptest.New(t)
	server := env.Server(t)
	admin := newClient(t, server.URL)
	admin.signIn("admin", env.AdminPassword, "operator-sekolah-2026")
	status, body := admin.json(http.MethodPost, "/admin/subjects", map[string]string{"code": "IPA", "name": "IPA"})
	if status != http.StatusCreated {
		t.Fatalf("create subject failed: %d %v", status, body)
	}
	base := "/subjects/" + body["data"].(map[string]any)["id"].(string) + "/questions"

	template := admin.do(http.MethodGet, base+"/template?format=csv", "", nil)
	if template.status != http.StatusOK || !strings.Contains(template.header.Get("Content-Disposition"), ".csv") {
		t.Fatalf("template download failed: %d %s", template.status, template.header.Get("Content-Disposition"))
	}
	header, err := sheet.Read(template.body)
	if err != nil || len(header) != 1 {
		t.Fatalf("template must contain a header row, got %v %v", header, err)
	}
	content := []byte(strings.Join(header[0], ",") + "\n=1+1 hasilnya?,pg,mudah,1,2,3,,,,B,,,,\n")

	for _, commit := range []string{"false", "true"} {
		uploaded := uploadSheet(t, admin, base+"/import-file?commit="+commit, "soal.csv", content)
		var result struct {
			Data struct {
				Questions []json.RawMessage `json:"questions"`
				Issues    []json.RawMessage `json:"issues"`
				Saved     int               `json:"saved"`
			} `json:"data"`
		}
		if err := json.Unmarshal(uploaded.body, &result); err != nil || uploaded.status != http.StatusOK {
			t.Fatalf("import commit=%s failed: %d %s", commit, uploaded.status, uploaded.body)
		}
		if len(result.Data.Questions) != 1 || len(result.Data.Issues) != 0 || (commit == "true") != (result.Data.Saved == 1) {
			t.Fatalf("unexpected import result for commit=%s: %s", commit, uploaded.body)
		}
	}

	exported := admin.do(http.MethodGet, base+"/export?format=csv&difficulty=easy", "", nil)
	if exported.status != http.StatusOK || !strings.Contains(string(exported.body), "'=1+1 hasilnya?") {
		t.Fatalf("export must contain the guarded question: %d %s", exported.status, exported.body)
	}
	empty := admin.do(http.MethodGet, base+"/export?format=xlsx&difficulty=hard", "", nil)
	if rows, err := sheet.Read(empty.body); empty.status != http.StatusOK || err != nil || len(rows) != 1 {
		t.Fatalf("filtered export must contain only the header, got %d %v %v", empty.status, rows, err)
	}
}
