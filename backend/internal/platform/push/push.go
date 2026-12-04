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
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"crypto/hkdf"
)

const (
	recordSize    = 4096
	saltSize      = 16
	authSize      = 16
	publicKeySize = 65
	tokenLifetime = 12 * time.Hour
	sendTimeout   = 15 * time.Second
)

var (
	ErrGone        = errors.New("push: subscription is gone")
	ErrInvalidKeys = errors.New("push: invalid subscription keys")
	b64            = base64.RawURLEncoding
)

type Keys struct {
	Public  string
	Private string
}

type Subscription struct {
	Endpoint string
	P256dh   string
	Auth     string
}

type Message struct {
	Payload []byte
	TTL     time.Duration
	Urgency string
}

func GenerateKeys() (Keys, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return Keys{}, err
	}
	private, err := key.Bytes()
	if err != nil {
		return Keys{}, err
	}
	public, err := key.PublicKey.Bytes()
	if err != nil {
		return Keys{}, err
	}
	return Keys{Public: b64.EncodeToString(public), Private: b64.EncodeToString(private)}, nil
}

func decode(value string) ([]byte, error) {
	return b64.DecodeString(stripPadding(value))
}

func stripPadding(value string) string {
	for len(value) > 0 && value[len(value)-1] == '=' {
		value = value[:len(value)-1]
	}
	return value
}

func ValidSubscription(sub Subscription) bool {
	public, err := decode(sub.P256dh)
	if err != nil || len(public) != publicKeySize {
		return false
	}
	if _, err := ecdh.P256().NewPublicKey(public); err != nil {
		return false
	}
	auth, err := decode(sub.Auth)
	return err == nil && len(auth) == authSize
}

func Encrypt(sub Subscription, plaintext []byte) ([]byte, error) {
	receiverBytes, err := decode(sub.P256dh)
	if err != nil {
		return nil, ErrInvalidKeys
	}
	receiver, err := ecdh.P256().NewPublicKey(receiverBytes)
	if err != nil {
		return nil, ErrInvalidKeys
	}
	authSecret, err := decode(sub.Auth)
	if err != nil || len(authSecret) != authSize {
		return nil, ErrInvalidKeys
	}
	sender, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	return seal(sender, receiver, authSecret, salt, plaintext)
}

func seal(sender *ecdh.PrivateKey, receiver *ecdh.PublicKey, authSecret, salt, plaintext []byte) ([]byte, error) {
	shared, err := sender.ECDH(receiver)
	if err != nil {
		return nil, err
	}
	senderPublic := sender.PublicKey().Bytes()
	cek, nonce, err := deriveKeys(shared, authSecret, salt, receiver.Bytes(), senderPublic)
	if err != nil {
		return nil, err
	}
	if len(plaintext)+1+aes.BlockSize > recordSize-saltSize-4-1-publicKeySize {
		return nil, fmt.Errorf("push: payload of %d bytes is too large", len(plaintext))
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	record := append(append([]byte{}, plaintext...), 0x02)
	var out bytes.Buffer
	out.Write(salt)
	_ = binary.Write(&out, binary.BigEndian, uint32(recordSize))
	out.WriteByte(byte(len(senderPublic)))
	out.Write(senderPublic)
	out.Write(gcm.Seal(nil, nonce, record, nil))
	return out.Bytes(), nil
}

func deriveKeys(shared, authSecret, salt, receiverPublic, senderPublic []byte) ([]byte, []byte, error) {
	info := append(append([]byte("WebPush: info\x00"), receiverPublic...), senderPublic...)
	ikm, err := hkdf.Key(sha256.New, shared, authSecret, string(info), 32)
	if err != nil {
		return nil, nil, err
	}
	prk, err := hkdf.Extract(sha256.New, ikm, salt)
	if err != nil {
		return nil, nil, err
	}
	cek, err := hkdf.Expand(sha256.New, prk, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, nil, err
	}
	nonce, err := hkdf.Expand(sha256.New, prk, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, nil, err
	}
	return cek, nonce, nil
}

func Token(keys Keys, endpoint, subject string, now time.Time) (string, error) {
	privateBytes, err := decode(keys.Private)
	if err != nil {
		return "", err
	}
	key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), privateBytes)
	if err != nil {
		return "", err
	}
	target, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	header := b64.EncodeToString([]byte(`{"typ":"JWT","alg":"ES256"}`))
	claims, err := json.Marshal(map[string]any{
		"aud": target.Scheme + "://" + target.Host,
		"exp": now.Add(tokenLifetime).Unix(),
		"sub": subject,
	})
	if err != nil {
		return "", err
	}
	signingInput := header + "." + b64.EncodeToString(claims)
	digest := sha256.Sum256([]byte(signingInput))
	r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
	if err != nil {
		return "", err
	}
	signature := make([]byte, 64)
	r.FillBytes(signature[:32])
	s.FillBytes(signature[32:])
	return signingInput + "." + b64.EncodeToString(signature), nil
}

type Sender struct {
	client *http.Client
}

func NewSender(client *http.Client) *Sender {
	if client == nil {
		client = &http.Client{Timeout: sendTimeout}
	}
	return &Sender{client: client}
}

func (s *Sender) Send(ctx context.Context, keys Keys, subject string, sub Subscription, msg Message, now time.Time) error {
	body, err := Encrypt(sub, msg.Payload)
	if err != nil {
		return err
	}
	token, err := Token(keys, sub.Endpoint, subject, now)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("TTL", strconv.Itoa(int(msg.TTL.Seconds())))
	if msg.Urgency != "" {
		req.Header.Set("Urgency", msg.Urgency)
	}
	req.Header.Set("Authorization", "vapid t="+token+", k="+stripPadding(keys.Public))
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return ErrGone
	case resp.StatusCode >= 300:
		return fmt.Errorf("push: service answered %d", resp.StatusCode)
	}
	return nil
}
