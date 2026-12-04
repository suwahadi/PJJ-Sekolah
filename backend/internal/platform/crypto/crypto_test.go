package crypto

import (
	"bytes"
	"context"
	"io"
	"testing"
)

func testKeyring(t *testing.T) *Keyring {
	t.Helper()
	keyring, err := NewKeyring(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	return keyring
}

func TestSettingSealRoundTrip(t *testing.T) {
	keyring := testKeyring(t)
	sealed, err := keyring.SealSetting("smtp-secret")
	if err != nil {
		t.Fatal(err)
	}
	if sealed == "smtp-secret" {
		t.Fatal("secret stored in plaintext")
	}
	opened, err := keyring.OpenSetting(sealed)
	if err != nil || opened != "smtp-secret" {
		t.Fatalf("open = %q, %v", opened, err)
	}
	other, _ := NewKeyring(bytes.Repeat([]byte{8}, 32))
	if _, err := other.OpenSetting(sealed); err == nil {
		t.Fatal("expected failure with a different master key")
	}
}

func TestPasswordHashVerify(t *testing.T) {
	hasher := NewHasher(2)
	params := ArgonParams{MemoryKiB: 8192, Iterations: 1, Parallelism: 1}
	ctx := context.Background()
	hash, err := hasher.Hash(ctx, "rahasia123", params)
	if err != nil {
		t.Fatal(err)
	}
	ok, got, err := hasher.Verify(ctx, "rahasia123", hash)
	if err != nil || !ok || got != params {
		t.Fatalf("verify = %v %v %v", ok, got, err)
	}
	ok, _, _ = hasher.Verify(ctx, "salah", hash)
	if ok {
		t.Fatal("wrong password accepted")
	}
	if _, _, err := hasher.Verify(ctx, "x", "not-a-hash"); err == nil {
		t.Fatal("expected invalid hash error")
	}
}

func TestStreamRoundTripAndTruncation(t *testing.T) {
	key := bytes.Repeat([]byte{3}, 32)
	payload := bytes.Repeat([]byte("data backup "), 20000)
	var sealed bytes.Buffer
	writer, err := NewSealWriter(&sealed, key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := NewOpenReader(bytes.NewReader(sealed.Bytes()), key)
	if err != nil {
		t.Fatal(err)
	}
	opened, err := io.ReadAll(reader)
	if err != nil || !bytes.Equal(opened, payload) {
		t.Fatalf("round trip failed: %v", err)
	}
	truncated := sealed.Bytes()[:sealed.Len()-100]
	reader, _ = NewOpenReader(bytes.NewReader(truncated), key)
	if _, err := io.ReadAll(reader); err == nil {
		t.Fatal("truncated stream accepted")
	}
}

func TestSignVerify(t *testing.T) {
	keyring := testKeyring(t)
	signature := keyring.Sign("file:123:1700000000")
	if !keyring.Verify("file:123:1700000000", signature) {
		t.Fatal("valid signature rejected")
	}
	if keyring.Verify("file:124:1700000000", signature) {
		t.Fatal("tampered message accepted")
	}
}
