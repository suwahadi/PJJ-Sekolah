package upload

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/davidbyttow/govips/v2/vips"
	"github.com/gabriel-vasile/mimetype"

	"pjj/internal/platform/config"
)

var vipsOnce sync.Once

func startVips() {
	vipsOnce.Do(func() {
		vips.LoggingSettings(func(string, vips.LogLevel, string) {}, vips.LogLevelError)
		_ = vips.Startup(&vips.Config{ConcurrencyLevel: 1, MaxCacheFiles: 0, MaxCacheMem: 0, MaxCacheSize: 0})
	})
}

func init() {
	mimetype.SetLimit(config.MimeSniffBytes)
}

func extensionOf(name string) string {
	ext := strings.TrimPrefix(strings.ToLower(path.Ext(name)), ".")
	if alias, ok := extensionAliases[ext]; ok {
		return alias
	}
	return ext
}

func cleanName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = path.Base(name)
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '"' || r == '/' || r == '<' || r == '>' {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." {
		name = "file"
	}
	runes := []rune(name)
	if len(runes) > config.MaxFileNameLen {
		ext := path.Ext(name)
		keep := max(config.MaxFileNameLen-len([]rune(ext)), 1)
		name = string(runes[:keep]) + ext
	}
	return name
}

func replaceExtension(name, ext string) string {
	base := strings.TrimSuffix(name, path.Ext(name))
	return base + "." + ext
}

type spooled struct {
	file   *os.File
	size   int64
	sha256 string
}

func (s *spooled) Close() {
	name := s.file.Name()
	_ = s.file.Close()
	_ = os.Remove(name)
}

func spool(body io.Reader, limit int64) (*spooled, error) {
	tmp, err := os.CreateTemp("", "pjj-upload-*")
	if err != nil {
		return nil, err
	}
	out := &spooled{file: tmp}
	hasher := sha256.New()
	written, err := io.Copy(io.MultiWriter(tmp, hasher), io.LimitReader(body, limit+1))
	if err != nil {
		out.Close()
		return nil, err
	}
	if written > limit {
		out.Close()
		return nil, errTooLarge
	}
	if written == 0 {
		out.Close()
		return nil, errFileRequired
	}
	out.size = written
	out.sha256 = hex.EncodeToString(hasher.Sum(nil))
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		out.Close()
		return nil, err
	}
	return out, nil
}

func detect(s *spooled, ext string) (string, error) {
	expected, ok := fileTypes[ext]
	if !ok {
		return "", errTypeNotAllowed
	}
	detected, err := mimetype.DetectReader(s.file)
	if err != nil {
		return "", err
	}
	if _, err := s.file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	for current := detected; current != nil; current = current.Parent() {
		if slices.Contains(expected.mimes, current.String()) {
			return expected.mimes[0], nil
		}
	}
	return "", errTypeMismatch
}

func containsMacro(s *spooled) (bool, error) {
	reader, err := zip.NewReader(s.file, s.size)
	if err != nil {
		return false, errTypeMismatch
	}
	for _, entry := range reader.File {
		if strings.EqualFold(path.Base(entry.Name), "vbaProject.bin") {
			return true, nil
		}
	}
	return false, nil
}

type imageOptions struct {
	maxPixels int
	quality   int
}

var encodeSlots = make(chan struct{}, config.ImageEncodeSlots)

func acquireEncodeSlot(ctx context.Context) (func(), error) {
	select {
	case encodeSlots <- struct{}{}:
		return func() { <-encodeSlots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func imageWithinLimit(name string) error {
	header, err := vips.LoadImageFromFile(name, vips.NewImportParams())
	if err != nil {
		return errImageInvalid
	}
	defer header.Close()
	if header.Width()*header.Height() > config.MaxImagePixels {
		return errImageInvalid
	}
	return nil
}

func reencodeImage(ctx context.Context, s *spooled, opts imageOptions) ([]byte, error) {
	startVips()
	release, err := acquireEncodeSlot(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	if err := imageWithinLimit(s.file.Name()); err != nil {
		return nil, err
	}
	image, err := vips.NewThumbnailWithSizeFromFile(s.file.Name(), opts.maxPixels, opts.maxPixels, vips.InterestingNone, vips.SizeDown)
	if err != nil {
		return nil, errImageInvalid
	}
	defer image.Close()
	encoded, _, err := image.ExportWebp(&vips.WebpExportParams{Quality: opts.quality, StripMetadata: true})
	if err != nil {
		return nil, errImageInvalid
	}
	return encoded, nil
}

const (
	RenderJPEG = "jpeg"
	RenderPNG  = "png"
)

func renderImage(data []byte, maxPixels int, format string) ([]byte, error) {
	startVips()
	image, err := vips.NewImageFromBuffer(data)
	if err != nil {
		return nil, errImageInvalid
	}
	defer image.Close()
	if image.Width()*image.Height() > config.MaxImagePixels {
		return nil, errImageInvalid
	}
	if image.Width() > maxPixels || image.Height() > maxPixels {
		if err := image.Thumbnail(maxPixels, maxPixels, vips.InterestingNone); err != nil {
			return nil, errImageInvalid
		}
	}
	var encoded []byte
	switch format {
	case RenderPNG:
		encoded, _, err = image.ExportPng(&vips.PngExportParams{StripMetadata: true, Compression: 6})
	default:
		if image.HasAlpha() {
			if err := image.Flatten(&vips.Color{R: 255, G: 255, B: 255}); err != nil {
				return nil, errImageInvalid
			}
		}
		encoded, _, err = image.ExportJpeg(&vips.JpegExportParams{Quality: config.RenderJPEGQuality, StripMetadata: true})
	}
	if err != nil {
		return nil, errImageInvalid
	}
	return encoded, nil
}

func renderSquare(data []byte, size int) ([]byte, error) {
	startVips()
	image, err := vips.NewImageFromBuffer(data)
	if err != nil {
		return nil, errImageInvalid
	}
	defer image.Close()
	if image.Width()*image.Height() > config.MaxImagePixels {
		return nil, errImageInvalid
	}
	if err := image.Thumbnail(size, size, vips.InterestingCentre); err != nil {
		return nil, errImageInvalid
	}
	encoded, _, err := image.ExportPng(&vips.PngExportParams{StripMetadata: true, Compression: 6})
	if err != nil {
		return nil, errImageInvalid
	}
	return encoded, nil
}
