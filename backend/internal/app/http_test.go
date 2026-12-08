package app_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"

	"pjj/internal/app/apptest"
	"pjj/internal/platform/sheet"
)

type client struct {
	t    *testing.T
	http *http.Client
	base string
	csrf string
	ua   string
}

func newClient(t *testing.T, base string) *client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &client{t: t, http: &http.Client{Jar: jar}, base: base + "/api/v1", ua: "Mozilla/5.0 test"}
}

type reply struct {
	status int
	header http.Header
	body   []byte
}

func (c *client) do(method, path, contentType string, body io.Reader) reply {
	c.t.Helper()
	req, err := http.NewRequest(method, c.base+path, body)
	if err != nil {
		c.t.Fatal(err)
	}
	req.Header.Set("User-Agent", c.ua)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.csrf != "" {
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return reply{status: resp.StatusCode, header: resp.Header, body: data}
}

func (c *client) json(method, path string, payload any) (int, map[string]any) {
	c.t.Helper()
	var body io.Reader
	contentType := ""
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			c.t.Fatal(err)
		}
		body = bytes.NewReader(raw)
		contentType = "application/json"
	}
	got := c.do(method, path, contentType, body)
	var decoded map[string]any
	if len(got.body) > 0 {
		if err := json.Unmarshal(got.body, &decoded); err != nil {
			c.t.Fatalf("decode %s %s: %v (%s)", method, path, err, got.body)
		}
	}
	return got.status, decoded
}

func (c *client) signIn(identifier, password, newPassword string) {
	c.t.Helper()
	status, body := c.json(http.MethodPost, "/auth/login", map[string]string{"identifier": identifier, "password": password})
	if status != http.StatusOK {
		c.t.Fatalf("login failed: %d %v", status, body)
	}
	c.csrf = body["data"].(map[string]any)["csrf_token"].(string)
	status, body = c.json(http.MethodPut, "/auth/password", map[string]string{"current_password": password, "new_password": newPassword})
	if status != http.StatusOK {
		c.t.Fatalf("change password failed: %d %v", status, body)
	}
	c.csrf = body["data"].(map[string]any)["csrf_token"].(string)
}

func TestAdminImportsTeachersOverHTTP(t *testing.T) {
	env := apptest.New(t)
	server := env.Server(t)
	admin := newClient(t, server.URL)
	admin.signIn("admin", env.AdminPassword, "operator-sekolah-2026")

	template := admin.do(http.MethodGet, "/admin/import-templates/teachers?format=xlsx", "", nil)
	if template.status != http.StatusOK || !strings.Contains(template.header.Get("Content-Disposition"), "teachers.xlsx") {
		t.Fatalf("template download failed: %d %s", template.status, template.header.Get("Content-Disposition"))
	}
	rows, err := sheet.Read(template.body)
	if err != nil || len(rows) != 1 {
		t.Fatalf("template must contain a header row, got %v %v", rows, err)
	}

	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, err := form.CreateFormFile("file", "guru.csv")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte(strings.Join(rows[0], ",") + "\n19800101,Budi Santoso,L,budi@example.id\n"))
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	uploaded := admin.do(http.MethodPost, "/admin/imports/teachers", form.FormDataContentType(), &buf)
	raw := uploaded.body
	if uploaded.status != http.StatusCreated {
		t.Fatalf("preview failed: %d %s", uploaded.status, raw)
	}
	var preview struct {
		Data struct {
			ID         string `json:"id"`
			ValidCount int    `json:"valid_count"`
			ErrorCount int    `json:"error_count"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &preview); err != nil {
		t.Fatal(err)
	}
	if preview.Data.ValidCount != 1 || preview.Data.ErrorCount != 0 {
		t.Fatalf("unexpected preview %s", raw)
	}
	status, body := admin.json(http.MethodPost, "/admin/imports/"+preview.Data.ID+"/commit", nil)
	if status != http.StatusAccepted || body["data"].(map[string]any)["status"] != "committing" {
		t.Fatalf("commit failed: %d %v", status, body)
	}

	status, body = admin.json(http.MethodPost, "/admin/academic-years", map[string]string{"name": "2026/2027", "starts_on": "2026-07-13", "ends_on": "2026-07-01"})
	fields, _ := body["error"].(map[string]any)["fields"].(map[string]any)
	if status != http.StatusUnprocessableEntity || fields["ends_on"] == nil {
		t.Fatalf("expected localized field error, got %d %v", status, body)
	}
	status, body = admin.json(http.MethodPost, "/admin/subjects", map[string]string{"code": strings.Repeat("X", 20), "name": "Matematika"})
	fields, _ = body["error"].(map[string]any)["fields"].(map[string]any)
	message, _ := fields["code"].(string)
	if status != http.StatusUnprocessableEntity || !strings.Contains(message, "16") {
		t.Fatalf("too-long message must include the limit, got %d %v", status, body)
	}

	teacher := newClient(t, server.URL)
	status, _ = teacher.json(http.MethodGet, "/admin/teachers", nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("anonymous access must be rejected, got %d", status)
	}
}

func TestUploadAndDownloadOverHTTP(t *testing.T) {
	env := apptest.New(t)
	server := env.Server(t)
	admin := newClient(t, server.URL)
	admin.http.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	admin.signIn("admin", env.AdminPassword, "operator-sekolah-2026")

	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, err := form.CreateFormFile("file", "jadwal ujian.pdf")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte("%PDF-1.4\n%%EOF\n"))
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	uploaded := admin.do(http.MethodPost, "/uploads?purpose=material", form.FormDataContentType(), &buf)
	if uploaded.status != http.StatusCreated {
		t.Fatalf("upload failed: %d %s", uploaded.status, uploaded.body)
	}
	var file struct {
		Data struct {
			ID           string `json:"id"`
			OriginalName string `json:"original_name"`
			Extension    string `json:"extension"`
		} `json:"data"`
	}
	if err := json.Unmarshal(uploaded.body, &file); err != nil {
		t.Fatal(err)
	}
	if file.Data.Extension != "pdf" || file.Data.OriginalName != "jadwal ujian.pdf" {
		t.Fatalf("unexpected file %+v", file.Data)
	}
	download := admin.do(http.MethodGet, "/files/"+file.Data.ID+"/download?inline=true", "", nil)
	if download.status != http.StatusFound || !strings.HasPrefix(download.header.Get("Location"), "https://files.test/") {
		t.Fatalf("download must redirect to a presigned URL, got %d %s", download.status, download.header.Get("Location"))
	}
	rejected := admin.do(http.MethodPost, "/uploads?purpose=unknown", form.FormDataContentType(), bytes.NewReader(nil))
	if rejected.status < 400 || rejected.status >= 500 {
		t.Fatalf("invalid upload must be a client error, got %d %s", rejected.status, rejected.body)
	}
}
