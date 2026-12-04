package crypto

import (
	"bytes"
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"io"
)

const (
	streamMagic     = "PJJBK1"
	streamChunkSize = 64 * 1024
	streamPrefixLen = 7
)

var ErrStreamCorrupt = errors.New("crypto: encrypted stream is corrupt")

type sealWriter struct {
	dst     io.Writer
	aead    cipher.AEAD
	prefix  []byte
	counter uint32
	buf     []byte
	closed  bool
}

func NewSealWriter(dst io.Writer, key []byte) (io.WriteCloser, error) {
	aead, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	prefix, err := RandomBytes(streamPrefixLen)
	if err != nil {
		return nil, err
	}
	if _, err := dst.Write(append([]byte(streamMagic), prefix...)); err != nil {
		return nil, err
	}
	return &sealWriter{dst: dst, aead: aead, prefix: prefix, buf: make([]byte, 0, streamChunkSize)}, nil
}

func (w *sealWriter) Write(p []byte) (int, error) {
	written := 0
	for len(p) > 0 {
		room := streamChunkSize - len(w.buf)
		take := min(room, len(p))
		w.buf = append(w.buf, p[:take]...)
		p = p[take:]
		written += take
		if len(w.buf) == streamChunkSize && len(p) > 0 {
			if err := w.flush(false); err != nil {
				return written, err
			}
		}
	}
	return written, nil
}

func (w *sealWriter) Close() error {
	if w.closed {
		return nil
	}
	w.closed = true
	return w.flush(true)
}

func (w *sealWriter) flush(final bool) error {
	nonce := streamNonce(w.prefix, w.counter, final)
	w.counter++
	sealed := w.aead.Seal(nil, nonce, w.buf, nil)
	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, uint32(len(sealed)))
	if _, err := w.dst.Write(header); err != nil {
		return err
	}
	if _, err := w.dst.Write(sealed); err != nil {
		return err
	}
	w.buf = w.buf[:0]
	return nil
}

func streamNonce(prefix []byte, counter uint32, final bool) []byte {
	nonce := make([]byte, 12)
	copy(nonce, prefix)
	binary.BigEndian.PutUint32(nonce[7:11], counter)
	if final {
		nonce[11] = 1
	}
	return nonce
}

type openReader struct {
	src     io.Reader
	aead    cipher.AEAD
	prefix  []byte
	counter uint32
	pending bytes.Buffer
	done    bool
}

func NewOpenReader(src io.Reader, key []byte) (io.Reader, error) {
	aead, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	header := make([]byte, len(streamMagic)+streamPrefixLen)
	if _, err := io.ReadFull(src, header); err != nil {
		return nil, ErrStreamCorrupt
	}
	if string(header[:len(streamMagic)]) != streamMagic {
		return nil, ErrStreamCorrupt
	}
	return &openReader{src: src, aead: aead, prefix: header[len(streamMagic):]}, nil
}

func (r *openReader) Read(p []byte) (int, error) {
	for r.pending.Len() == 0 {
		if r.done {
			return 0, io.EOF
		}
		if err := r.next(); err != nil {
			return 0, err
		}
	}
	return r.pending.Read(p)
}

func (r *openReader) next() error {
	header := make([]byte, 4)
	if _, err := io.ReadFull(r.src, header); err != nil {
		return ErrStreamCorrupt
	}
	size := binary.BigEndian.Uint32(header)
	if size > streamChunkSize+uint32(r.aead.Overhead()) {
		return ErrStreamCorrupt
	}
	sealed := make([]byte, size)
	if _, err := io.ReadFull(r.src, sealed); err != nil {
		return ErrStreamCorrupt
	}
	plain, err := r.aead.Open(nil, streamNonce(r.prefix, r.counter, false), sealed, nil)
	if err != nil {
		plain, err = r.aead.Open(nil, streamNonce(r.prefix, r.counter, true), sealed, nil)
		if err != nil {
			return ErrStreamCorrupt
		}
		r.done = true
	}
	r.counter++
	r.pending.Write(plain)
	return nil
}
