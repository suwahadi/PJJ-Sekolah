package storage

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pjj/internal/platform/config"
)

type received struct {
	path        string
	payloadHash string
	body        []byte
}

func fakeS3(t *testing.T) (*httptest.Server, *[]received) {
	t.Helper()
	var calls []received
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}
		calls = append(calls, received{path: r.URL.Path, payloadHash: r.Header.Get("X-Amz-Content-Sha256"), body: body})
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	return server, &calls
}

func localBucketFor(endpoint string) *Bucket {
	manager := NewManager(config.Config{
		PublicHost: "localhost",
		S3:         config.S3{Endpoint: endpoint, AccessKey: "key", SecretKey: "secret", Bucket: "files"},
	}, nil)
	return manager.Local()
}

func TestPutStreamsNonSeekableBodyOverPlainHTTP(t *testing.T) {
	server, calls := fakeS3(t)
	payload := "restored object content"
	body := io.MultiReader(strings.NewReader(payload))

	err := localBucketFor(server.URL).Put(context.Background(), "material/a", body, int64(len(payload)), "application/octet-stream")
	if err != nil {
		t.Fatalf("put non-seekable body: %v", err)
	}
	if len(*calls) != 1 {
		t.Fatalf("calls = %d, want 1", len(*calls))
	}
	call := (*calls)[0]
	if call.path != "/files/material/a" {
		t.Errorf("path = %q", call.path)
	}
	if call.payloadHash != "UNSIGNED-PAYLOAD" {
		t.Errorf("payload hash header = %q, want UNSIGNED-PAYLOAD", call.payloadHash)
	}
	if string(call.body) != payload {
		t.Errorf("body = %q, want %q", call.body, payload)
	}
}

func TestPutSignsSeekableBody(t *testing.T) {
	server, calls := fakeS3(t)
	payload := []byte("uploaded image")

	err := localBucketFor(server.URL).Put(context.Background(), "material/b", bytes.NewReader(payload), int64(len(payload)), "image/webp")
	if err != nil {
		t.Fatalf("put seekable body: %v", err)
	}
	call := (*calls)[0]
	if call.payloadHash == "UNSIGNED-PAYLOAD" || call.payloadHash == "" {
		t.Errorf("payload hash header = %q, want a signed SHA-256", call.payloadHash)
	}
	if !bytes.Equal(call.body, payload) {
		t.Errorf("body = %q, want %q", call.body, payload)
	}
}
