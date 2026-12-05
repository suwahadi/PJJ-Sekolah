package backup

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash"
	"io"
	"time"

	"pjj/internal/platform/config"
)

const (
	archiveMagic   = "PJJBAK\x00\x01"
	archiveFormat  = 1
	formatObjects  = 2
	tagEntry       = 'E'
	tagEnd         = 'Z'
	maxEntryName   = 1024
	manifestEntry  = "manifest.json"
	databaseEntry  = "database.dump"
	objectPrefix   = "objects/"
	objectsEntry   = "objects.json"
	maxManifestLen = 64 << 20
)

var errArchiveCorrupt = errors.New("backup archive is corrupt")

type EntrySum struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type Manifest struct {
	Format        int        `json:"format"`
	AppVersion    string     `json:"app_version"`
	SchemaVersion int64      `json:"schema_version"`
	CreatedAt     time.Time  `json:"created_at"`
	IncludeFiles  bool       `json:"include_files"`
	Objects       int        `json:"objects"`
	Entries       []EntrySum `json:"entries"`
}

func (m Manifest) size(name string) int64 {
	for _, entry := range m.Entries {
		if entry.Name == name {
			return entry.Size
		}
	}
	return -1
}

type archiveWriter struct {
	out  *bufio.Writer
	buf  []byte
	sums []EntrySum
}

func newArchiveWriter(w io.Writer) (*archiveWriter, error) {
	out := bufio.NewWriterSize(w, config.BackupChunkBytes)
	if _, err := out.WriteString(archiveMagic); err != nil {
		return nil, err
	}
	return &archiveWriter{out: out, buf: make([]byte, config.BackupChunkBytes)}, nil
}

func (a *archiveWriter) header(name string) error {
	if name == "" || len(name) > maxEntryName {
		return errArchiveCorrupt
	}
	if err := a.out.WriteByte(tagEntry); err != nil {
		return err
	}
	if err := binary.Write(a.out, binary.BigEndian, uint16(len(name))); err != nil {
		return err
	}
	_, err := a.out.WriteString(name)
	return err
}

func (a *archiveWriter) body(r io.Reader) (EntrySum, error) {
	digest := sha256.New()
	var size int64
	for {
		n, err := io.ReadFull(r, a.buf)
		if n > 0 {
			chunk := a.buf[:n]
			digest.Write(chunk)
			size += int64(n)
			if werr := binary.Write(a.out, binary.BigEndian, uint32(n)); werr != nil {
				return EntrySum{}, werr
			}
			if _, werr := a.out.Write(chunk); werr != nil {
				return EntrySum{}, werr
			}
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			break
		}
		if err != nil {
			return EntrySum{}, err
		}
	}
	if err := binary.Write(a.out, binary.BigEndian, uint32(0)); err != nil {
		return EntrySum{}, err
	}
	return EntrySum{Size: size, SHA256: hex.EncodeToString(digest.Sum(nil))}, nil
}

func (a *archiveWriter) Add(name string, r io.Reader) error {
	if name == manifestEntry {
		return errArchiveCorrupt
	}
	if err := a.header(name); err != nil {
		return err
	}
	sum, err := a.body(r)
	if err != nil {
		return err
	}
	sum.Name = name
	a.sums = append(a.sums, sum)
	return nil
}

func (a *archiveWriter) Finish(m Manifest) error {
	m.Entries = a.sums
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if err := a.header(manifestEntry); err != nil {
		return err
	}
	if _, err := a.body(bytes.NewReader(raw)); err != nil {
		return err
	}
	if err := a.out.WriteByte(tagEnd); err != nil {
		return err
	}
	return a.out.Flush()
}

type archiveReader struct {
	in      *bufio.Reader
	current *entryReader
}

func newArchiveReader(r io.Reader) (*archiveReader, error) {
	in := bufio.NewReaderSize(r, config.BackupChunkBytes)
	magic := make([]byte, len(archiveMagic))
	if _, err := io.ReadFull(in, magic); err != nil || string(magic) != archiveMagic {
		return nil, errArchiveCorrupt
	}
	return &archiveReader{in: in}, nil
}

func (a *archiveReader) Next() (string, io.Reader, error) {
	if a.current != nil {
		if _, err := io.Copy(io.Discard, a.current); err != nil {
			return "", nil, err
		}
	}
	tag, err := a.in.ReadByte()
	if err != nil {
		return "", nil, errArchiveCorrupt
	}
	if tag == tagEnd {
		return "", nil, io.EOF
	}
	if tag != tagEntry {
		return "", nil, errArchiveCorrupt
	}
	var length uint16
	if err := binary.Read(a.in, binary.BigEndian, &length); err != nil || length == 0 || int(length) > maxEntryName {
		return "", nil, errArchiveCorrupt
	}
	name := make([]byte, length)
	if _, err := io.ReadFull(a.in, name); err != nil {
		return "", nil, errArchiveCorrupt
	}
	a.current = &entryReader{in: a.in}
	return string(name), a.current, nil
}

type entryReader struct {
	in        *bufio.Reader
	remaining uint32
	done      bool
}

func (e *entryReader) Read(p []byte) (int, error) {
	if e.done {
		return 0, io.EOF
	}
	if e.remaining == 0 {
		if err := binary.Read(e.in, binary.BigEndian, &e.remaining); err != nil {
			return 0, errArchiveCorrupt
		}
		if e.remaining == 0 {
			e.done = true
			return 0, io.EOF
		}
		if e.remaining > config.BackupChunkBytes {
			return 0, errArchiveCorrupt
		}
	}
	if uint32(len(p)) > e.remaining {
		p = p[:e.remaining]
	}
	n, err := e.in.Read(p)
	e.remaining -= uint32(n)
	if err != nil && !errors.Is(err, io.EOF) {
		return n, err
	}
	if n == 0 {
		return 0, errArchiveCorrupt
	}
	return n, nil
}

type countingHash struct {
	hash.Hash
	size int64
}

func (c *countingHash) Write(p []byte) (int, error) {
	c.size += int64(len(p))
	return c.Hash.Write(p)
}

func parseManifest(r io.Reader) (*Manifest, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxManifestLen))
	if err != nil {
		return nil, err
	}
	var parsed Manifest
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, errArchiveCorrupt
	}
	return &parsed, nil
}

func verifyArchive(r io.Reader) (Manifest, error) {
	archive, err := newArchiveReader(r)
	if err != nil {
		return Manifest{}, err
	}
	var seen []EntrySum
	var manifest *Manifest
	for {
		name, entry, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Manifest{}, err
		}
		if manifest != nil {
			return Manifest{}, errArchiveCorrupt
		}
		if name == manifestEntry {
			if manifest, err = parseManifest(entry); err != nil {
				return Manifest{}, err
			}
			continue
		}
		digest := &countingHash{Hash: sha256.New()}
		if _, err := io.Copy(digest, entry); err != nil {
			return Manifest{}, err
		}
		seen = append(seen, EntrySum{Name: name, Size: digest.size, SHA256: hex.EncodeToString(digest.Sum(nil))})
	}
	if manifest == nil || (manifest.Format != archiveFormat && manifest.Format != formatObjects) || len(manifest.Entries) != len(seen) {
		return Manifest{}, errArchiveCorrupt
	}
	for i, entry := range seen {
		if manifest.Entries[i] != entry {
			return Manifest{}, errArchiveCorrupt
		}
	}
	return *manifest, nil
}
