package backup

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"pjj/internal/platform/config"
	"pjj/internal/platform/crypto"
	"pjj/internal/platform/storage"
)

const (
	objectsDir     = "objects"
	objectSuffix   = ".obj"
	sidecarSuffix  = ".json"
	maxObjectKey   = 512
	objectFileMode = 0o600
	objectDirMode  = 0o700
)

var (
	errObjectKey     = errors.New("backup: invalid object key")
	errObjectChanged = errors.New("backup: stored object does not match its checksum")
)

type ObjectEntry struct {
	Key    string `json:"key"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type storedSidecar struct {
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

func validObjectKey(key string) bool {
	if key == "" || len(key) > maxObjectKey {
		return false
	}
	for _, r := range key {
		if !keyRune(r) {
			return false
		}
	}
	for segment := range strings.SplitSeq(key, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

func keyRune(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		return true
	}
	return r == '-' || r == '_' || r == '.' || r == '/'
}

func (s *Service) objectRoot() string {
	return filepath.Join(s.dir, objectsDir)
}

func (s *Service) objectPath(key, suffix string) string {
	return filepath.Join(s.objectRoot(), filepath.FromSlash(key)+suffix)
}

func (s *Service) storedEntry(key string) (ObjectEntry, bool) {
	raw, err := os.ReadFile(s.objectPath(key, sidecarSuffix))
	if err != nil {
		return ObjectEntry{}, false
	}
	var sidecar storedSidecar
	if json.Unmarshal(raw, &sidecar) != nil {
		return ObjectEntry{}, false
	}
	if _, err := os.Stat(s.objectPath(key, objectSuffix)); err != nil {
		return ObjectEntry{}, false
	}
	return ObjectEntry{Key: key, Size: sidecar.Size, SHA256: sidecar.SHA256}, true
}

func (s *Service) storeObjects(ctx context.Context) ([]ObjectEntry, error) {
	var entries []ObjectEntry
	err := s.objects.EachObject(ctx, func(ref storage.FileRef) error {
		entry, err := s.storeObject(ctx, ref)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
		return nil
	})
	return entries, err
}

func (s *Service) storeObject(ctx context.Context, ref storage.FileRef) (ObjectEntry, error) {
	if !validObjectKey(ref.Key) {
		return ObjectEntry{}, errObjectKey
	}
	if entry, ok := s.storedEntry(ref.Key); ok {
		return entry, nil
	}
	body, err := s.objects.OpenObject(ctx, ref)
	if err != nil {
		return ObjectEntry{}, err
	}
	defer func() { _ = body.Close() }()
	if err := os.MkdirAll(filepath.Dir(s.objectPath(ref.Key, objectSuffix)), objectDirMode); err != nil {
		return ObjectEntry{}, err
	}
	digest := &countingHash{Hash: sha256.New()}
	if err := writeAtomically(s.objectPath(ref.Key, objectSuffix), func(w io.Writer) error {
		sealed, err := crypto.NewSealWriter(w, s.keys.BackupKey())
		if err != nil {
			return err
		}
		if _, err := io.Copy(sealed, io.TeeReader(body, digest)); err != nil {
			return err
		}
		return sealed.Close()
	}); err != nil {
		return ObjectEntry{}, err
	}
	entry := ObjectEntry{Key: ref.Key, Size: digest.size, SHA256: hex.EncodeToString(digest.Sum(nil))}
	raw, err := json.Marshal(storedSidecar{Size: entry.Size, SHA256: entry.SHA256})
	if err != nil {
		return ObjectEntry{}, err
	}
	if err := writeAtomically(s.objectPath(ref.Key, sidecarSuffix), func(w io.Writer) error {
		_, err := w.Write(raw)
		return err
	}); err != nil {
		return ObjectEntry{}, err
	}
	return entry, nil
}

func writeAtomically(path string, write func(io.Writer) error) error {
	partial := filepath.Clean(path + partialSuffix)
	file, err := os.OpenFile(partial, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, objectFileMode)
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		_ = file.Close()
		if !keep {
			_ = os.Remove(partial)
		}
	}()
	buffered := bufio.NewWriterSize(file, config.BackupChunkBytes)
	if err := write(buffered); err != nil {
		return err
	}
	if err := buffered.Flush(); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(partial, path); err != nil {
		return err
	}
	keep = true
	return nil
}

type storedReader struct {
	file   *os.File
	plain  io.Reader
	digest *countingHash
	entry  ObjectEntry
}

func (r *storedReader) Read(p []byte) (int, error) {
	n, err := r.plain.Read(p)
	_, _ = r.digest.Write(p[:n])
	return n, err
}

func (r *storedReader) Verify() error {
	if _, err := io.Copy(io.Discard, r); err != nil {
		return err
	}
	if r.digest.size != r.entry.Size || hex.EncodeToString(r.digest.Sum(nil)) != r.entry.SHA256 {
		return errObjectChanged
	}
	return nil
}

func (r *storedReader) Close() error {
	return r.file.Close()
}

func (s *Service) openStored(entry ObjectEntry) (*storedReader, error) {
	if !validObjectKey(entry.Key) {
		return nil, errObjectKey
	}
	file, err := os.Open(s.objectPath(entry.Key, objectSuffix))
	if err != nil {
		return nil, err
	}
	plain, err := crypto.NewOpenReader(bufio.NewReaderSize(file, config.BackupChunkBytes), s.keys.BackupKey())
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	return &storedReader{file: file, plain: plain, digest: &countingHash{Hash: sha256.New()}, entry: entry}, nil
}

func (s *Service) missingStored(entries []ObjectEntry) int {
	missing := 0
	for _, entry := range entries {
		if !validObjectKey(entry.Key) {
			missing++
			continue
		}
		if _, err := os.Stat(s.objectPath(entry.Key, objectSuffix)); err != nil {
			missing++
		}
	}
	return missing
}

func (s *Service) newObjectBytes(ctx context.Context) (uint64, error) {
	var total uint64
	err := s.objects.EachObject(ctx, func(ref storage.FileRef) error {
		if !validObjectKey(ref.Key) {
			return errObjectKey
		}
		if _, ok := s.storedEntry(ref.Key); !ok && ref.Size > 0 {
			total += uint64(ref.Size)
		}
		return nil
	})
	return total, err
}

func (s *Service) sweepObjects(ctx context.Context) error {
	root := s.objectRoot()
	if _, err := os.Stat(root); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	referenced, err := s.referencedObjects(ctx)
	if err != nil {
		s.logger.WarnContext(ctx, "backup object sweep skipped", "error", err)
		return nil
	}
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name := filepath.ToSlash(strings.TrimPrefix(path, root+string(filepath.Separator)))
		var key string
		switch {
		case strings.HasSuffix(name, partialSuffix):
			return removeIfPresent(path)
		case strings.HasSuffix(name, objectSuffix):
			key = strings.TrimSuffix(name, objectSuffix)
		case strings.HasSuffix(name, sidecarSuffix):
			key = strings.TrimSuffix(name, sidecarSuffix)
		default:
			return nil
		}
		if referenced[key] {
			return nil
		}
		return removeIfPresent(path)
	})
}

func removeIfPresent(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (s *Service) referencedObjects(ctx context.Context) (map[string]bool, error) {
	backups, err := s.repo.All(ctx)
	if err != nil {
		return nil, err
	}
	referenced := map[string]bool{}
	for _, b := range backups {
		if !b.Ready() {
			continue
		}
		entries, _, err := s.objectList(filepath.Join(s.dir, *b.FileName))
		if errors.Is(err, errFileMissing) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			referenced[entry.Key] = true
		}
	}
	return referenced, nil
}

func (s *Service) objectList(path string) ([]ObjectEntry, bool, error) {
	opened, err := s.openArchive(path)
	if err != nil {
		return nil, false, err
	}
	defer opened.Close()
	return readObjectList(opened.archive)
}

func readObjectList(archive *archiveReader) ([]ObjectEntry, bool, error) {
	name, entry, err := archive.Next()
	if err != nil {
		return nil, false, err
	}
	if name != objectsEntry {
		return nil, false, nil
	}
	raw, err := io.ReadAll(io.LimitReader(entry, maxManifestLen))
	if err != nil {
		return nil, false, err
	}
	var entries []ObjectEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, false, errArchiveCorrupt
	}
	return entries, true, nil
}
