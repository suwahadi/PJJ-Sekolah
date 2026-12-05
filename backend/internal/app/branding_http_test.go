package app_test

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"net/http"
	"testing"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/setting"
	"pjj/internal/modules/upload"
)

func decodeIcon(t *testing.T, body []byte) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(body))
	if err != nil {
		t.Fatalf("icon is not a PNG: %v", err)
	}
	return img
}

func TestManifestAndIconsOverHTTP(t *testing.T) {
	env := apptest.New(t)
	server := env.Server(t)
	visitor := newClient(t, server.URL)

	manifest := visitor.do(http.MethodGet, "/manifest.webmanifest", "", nil)
	if manifest.status != http.StatusOK || manifest.header.Get("Content-Type") != "application/manifest+json" {
		t.Fatalf("manifest failed: %d %s", manifest.status, manifest.header)
	}
	status, body := visitor.json(http.MethodGet, "/manifest.webmanifest", nil)
	icons, _ := body["icons"].([]any)
	if status != http.StatusOK || body["name"] != "PJJ Sekolah" || body["theme_color"] != "#12403c" || len(icons) != 2 {
		t.Fatalf("unexpected manifest %v", body)
	}

	fallback := visitor.do(http.MethodGet, "/branding/icons/192.png", "", nil)
	if fallback.status != http.StatusOK || decodeIcon(t, fallback.body).Bounds().Dx() != 192 {
		t.Fatalf("fallback icon failed: %d", fallback.status)
	}
	if missing := visitor.do(http.MethodGet, "/branding/icons/100.png", "", nil); missing.status != http.StatusNotFound {
		t.Fatalf("unknown sizes are not served, got %d", missing.status)
	}
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/branding/icons/192.png", nil)
	req.Header.Set("If-None-Match", fallback.header.Get("ETag"))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotModified {
		t.Fatalf("unchanged icons must revalidate, got %d", resp.StatusCode)
	}

	var source bytes.Buffer
	if err := png.Encode(&source, image.NewRGBA(image.Rect(0, 0, 800, 400))); err != nil {
		t.Fatal(err)
	}
	file, err := env.Uploads.Upload(context.Background(), env.Admin, upload.PurposeBranding, "ikon.png", &source)
	if err != nil {
		t.Fatal(err)
	}
	env.SetSetting(t, setting.GroupBranding, setting.KeyPWAIcon, file.ID.String())
	rendered := visitor.do(http.MethodGet, "/branding/icons/512.png", "", nil)
	bounds := decodeIcon(t, rendered.body).Bounds()
	if rendered.status != http.StatusOK || bounds.Dx() != 512 || bounds.Dy() != 512 {
		t.Fatalf("uploaded icons are cropped to a square: %d %v", rendered.status, bounds)
	}
	if again := visitor.do(http.MethodGet, "/branding/icons/192.png", "", nil); again.header.Get("ETag") == fallback.header.Get("ETag") {
		t.Fatal("a new icon must change the ETag")
	}
}
