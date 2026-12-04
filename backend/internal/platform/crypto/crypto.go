package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"math/big"
)

const (
	purposeSettings     = "pjj/settings/v1"
	purposeBackup       = "pjj/backup/v1"
	purposeSigning      = "pjj/signing/v1"
	purposeSeed         = "pjj/seed/v1"
	purposeInitialLogin = "pjj/initial-login/v1"
	keyLength           = 32
)

var ErrDecrypt = errors.New("crypto: unable to decrypt value")

type Keyring struct {
	settings   []byte
	backup     []byte
	signing    []byte
	seed       []byte
	credential []byte
}

func NewKeyring(master []byte) (*Keyring, error) {
	derive := func(purpose string) ([]byte, error) {
		return hkdf.Key(sha256.New, master, nil, purpose, keyLength)
	}
	settings, err := derive(purposeSettings)
	if err != nil {
		return nil, err
	}
	backup, err := derive(purposeBackup)
	if err != nil {
		return nil, err
	}
	signing, err := derive(purposeSigning)
	if err != nil {
		return nil, err
	}
	seed, err := derive(purposeSeed)
	if err != nil {
		return nil, err
	}
	credential, err := derive(purposeInitialLogin)
	if err != nil {
		return nil, err
	}
	return &Keyring{settings: settings, backup: backup, signing: signing, seed: seed, credential: credential}, nil
}

func (k *Keyring) SealSetting(plaintext string) (string, error) {
	return sealString(k.settings, plaintext)
}

func (k *Keyring) OpenSetting(encoded string) (string, error) {
	return openString(k.settings, encoded)
}

func (k *Keyring) SealCredential(plaintext string) (string, error) {
	return sealString(k.credential, plaintext)
}

func (k *Keyring) OpenCredential(encoded string) (string, error) {
	return openString(k.credential, encoded)
}

func sealString(key []byte, plaintext string) (string, error) {
	sealed, err := seal(key, []byte(plaintext))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func openString(key []byte, encoded string) (string, error) {
	sealed, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", ErrDecrypt
	}
	plaintext, err := open(key, sealed)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

func (k *Keyring) BackupKey() []byte {
	return k.backup
}

func (k *Keyring) SeedKey() []byte {
	return k.seed
}

func (k *Keyring) Sign(message string) string {
	mac := hmacSHA256(k.signing, []byte(message))
	return base64.RawURLEncoding.EncodeToString(mac)
}

func (k *Keyring) Verify(message, signature string) bool {
	expected := k.Sign(message)
	return subtle.ConstantTimeCompare([]byte(expected), []byte(signature)) == 1
}

func seal(key, plaintext []byte) ([]byte, error) {
	aead, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, plaintext, nil), nil
}

func open(key, sealed []byte) ([]byte, error) {
	aead, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	if len(sealed) < aead.NonceSize() {
		return nil, ErrDecrypt
	}
	nonce, ciphertext := sealed[:aead.NonceSize()], sealed[aead.NonceSize():]
	plaintext, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, ErrDecrypt
	}
	return plaintext, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func RandomToken(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func RandomBytes(size int) ([]byte, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	return buf, nil
}

const readableAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

func ReadablePassword(length int) (string, error) {
	out := make([]byte, length)
	limit := big.NewInt(int64(len(readableAlphabet)))
	for i := range out {
		n, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", err
		}
		out[i] = readableAlphabet[n.Int64()]
	}
	return string(out), nil
}

func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

type HashingReader struct {
	reader io.Reader
	hash   hashState
}

type hashState interface {
	io.Writer
	Sum([]byte) []byte
}

func NewHashingReader(r io.Reader) *HashingReader {
	return &HashingReader{reader: r, hash: sha256.New()}
}

func (h *HashingReader) Read(p []byte) (int, error) {
	n, err := h.reader.Read(p)
	if n > 0 {
		_, _ = h.hash.Write(p[:n])
	}
	return n, err
}

func (h *HashingReader) SumHex() string {
	return hex.EncodeToString(h.hash.Sum(nil))
}

func hmacSHA256(key, message []byte) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(message)
	return mac.Sum(nil)
}
