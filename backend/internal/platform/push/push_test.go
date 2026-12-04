package push

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func mustDecode(t *testing.T, value string) []byte {
	t.Helper()
	out, err := decode(value)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func decrypt(receiver *ecdh.PrivateKey, authSecret, body []byte) ([]byte, error) {
	header := saltSize + 4 + 1
	if len(body) < header || len(body) < header+int(body[saltSize+4]) {
		return nil, errors.New("body too short")
	}
	idLen := int(body[saltSize+4])
	senderPublic, err := ecdh.P256().NewPublicKey(body[header : header+idLen])
	if err != nil {
		return nil, err
	}
	shared, err := receiver.ECDH(senderPublic)
	if err != nil {
		return nil, err
	}
	cek, nonce, err := deriveKeys(shared, authSecret, body[:saltSize], receiver.PublicKey().Bytes(), senderPublic.Bytes())
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, nonce, body[header+idLen:], nil)
	if err != nil {
		return nil, err
	}
	end := bytes.LastIndexByte(plain, 0x02)
	if end < 0 {
		return nil, errors.New("missing delimiter")
	}
	return plain[:end], nil
}

func TestRFC8291Vector(t *testing.T) {
	sender, err := ecdh.P256().NewPrivateKey(mustDecode(t, "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if err != nil {
		t.Fatal(err)
	}
	receiver, err := ecdh.P256().NewPublicKey(mustDecode(t, "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"))
	if err != nil {
		t.Fatal(err)
	}
	authSecret := mustDecode(t, "BTBZMqHH6r4Tts7J_aSIgg")
	salt := mustDecode(t, "DGv6ra1nlYgDCS1FRnbzlw")
	shared, err := sender.ECDH(receiver)
	if err != nil {
		t.Fatal(err)
	}
	cek, nonce, err := deriveKeys(shared, authSecret, salt, receiver.Bytes(), sender.PublicKey().Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if b64.EncodeToString(cek) != "oIhVW04MRdy2XN9CiKLxTg" || b64.EncodeToString(nonce) != "4h_95klXJ5E_qnoN" {
		t.Fatalf("derived keys differ: cek=%s nonce=%s", b64.EncodeToString(cek), b64.EncodeToString(nonce))
	}
	body, err := seal(sender, receiver, authSecret, salt, []byte("When I grow up, I want to be a watermelon"))
	if err != nil {
		t.Fatal(err)
	}
	want := "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if got := b64.EncodeToString(body); got != want {
		t.Fatalf("ciphertext differs from RFC 8291:\n got %s\nwant %s", got, want)
	}
	receiverKey, err := ecdh.P256().NewPrivateKey(mustDecode(t, "q1dXpw3UpT5VOmu_cf_v6ih07Aems3njxI-JWgLcM94"))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := decrypt(receiverKey, authSecret, body)
	if err != nil || string(plain) != "When I grow up, I want to be a watermelon" {
		t.Fatalf("round trip failed: %q %v", plain, err)
	}
}

func newSubscriber(t *testing.T, endpoint string) (Subscription, *ecdh.PrivateKey, []byte) {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, authSize)
	if _, err := rand.Read(auth); err != nil {
		t.Fatal(err)
	}
	return Subscription{Endpoint: endpoint, P256dh: b64.EncodeToString(key.PublicKey().Bytes()), Auth: b64.EncodeToString(auth) + "=="}, key, auth
}

func verifyToken(t *testing.T, header, public, audience string) {
	t.Helper()
	if !strings.HasPrefix(header, "vapid t=") || !strings.HasSuffix(header, ", k="+public) {
		t.Fatalf("unexpected authorization header %q", header)
	}
	token := strings.TrimSuffix(strings.TrimPrefix(header, "vapid t="), ", k="+public)
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token must have three parts: %s", token)
	}
	var claims map[string]any
	if err := json.Unmarshal(mustDecode(t, parts[1]), &claims); err != nil {
		t.Fatal(err)
	}
	if claims["aud"] != audience || claims["sub"] != "mailto:admin@sekolah.sch.id" {
		t.Fatalf("unexpected claims %v", claims)
	}
	key, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), mustDecode(t, public))
	if err != nil {
		t.Fatal(err)
	}
	signature := mustDecode(t, parts[2])
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(key, digest[:], new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])) {
		t.Fatal("VAPID signature does not verify")
	}
}

func TestSendDeliversEncryptedPayload(t *testing.T) {
	keys, err := GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	var received []byte
	var headers http.Header
	status := http.StatusCreated
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received, _ = io.ReadAll(r.Body)
		headers = r.Header.Clone()
		w.WriteHeader(status)
	}))
	defer server.Close()

	sub, key, auth := newSubscriber(t, server.URL+"/push/abc")
	if !ValidSubscription(sub) {
		t.Fatal("generated subscription must be valid")
	}
	sender := NewSender(server.Client())
	msg := Message{Payload: []byte(`{"title":"Halo"}`), TTL: time.Hour, Urgency: "normal"}
	if err := sender.Send(context.Background(), keys, "mailto:admin@sekolah.sch.id", sub, msg, time.Now()); err != nil {
		t.Fatal(err)
	}
	if headers.Get("Content-Encoding") != "aes128gcm" || headers.Get("TTL") != "3600" || headers.Get("Urgency") != "normal" {
		t.Fatalf("unexpected headers %v", headers)
	}
	verifyToken(t, headers.Get("Authorization"), keys.Public, server.URL)
	plain, err := decrypt(key, auth, received)
	if err != nil || string(plain) != `{"title":"Halo"}` {
		t.Fatalf("subscriber cannot decrypt: %q %v", plain, err)
	}

	status = http.StatusGone
	if err := sender.Send(context.Background(), keys, "mailto:admin@sekolah.sch.id", sub, msg, time.Now()); !errors.Is(err, ErrGone) {
		t.Fatalf("expected ErrGone, got %v", err)
	}
	status = http.StatusInternalServerError
	if err := sender.Send(context.Background(), keys, "mailto:admin@sekolah.sch.id", sub, msg, time.Now()); err == nil || errors.Is(err, ErrGone) {
		t.Fatalf("expected a retryable error, got %v", err)
	}
	if ValidSubscription(Subscription{P256dh: "short", Auth: sub.Auth}) {
		t.Fatal("broken keys must be rejected")
	}
	if _, err := Encrypt(sub, bytes.Repeat([]byte("x"), recordSize)); err == nil {
		t.Fatal("oversized payload must be rejected")
	}
}
