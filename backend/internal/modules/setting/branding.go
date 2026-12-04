package setting

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"log/slog"
	"slices"
	"strconv"
	"sync"

	"github.com/google/uuid"

	"pjj/internal/platform/config"
	"pjj/internal/platform/fault"
)

type IconRenderer interface {
	RenderIcon(ctx context.Context, id uuid.UUID, size int) ([]byte, error)
}

type ManifestIcon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose"`
}

type Manifest struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	ShortName       string         `json:"short_name"`
	Description     string         `json:"description,omitempty"`
	Lang            string         `json:"lang"`
	StartURL        string         `json:"start_url"`
	Scope           string         `json:"scope"`
	Display         string         `json:"display"`
	ThemeColor      string         `json:"theme_color"`
	BackgroundColor string         `json:"background_color"`
	Icons           []ManifestIcon `json:"icons"`
}

type Icon struct {
	Data []byte
	ETag string
}

type Branding struct {
	settings *Service
	icons    IconRenderer
	logger   *slog.Logger
	mu       sync.Mutex
	cache    map[string]Icon
}

func NewBranding(settings *Service, icons IconRenderer, logger *slog.Logger) *Branding {
	return &Branding{settings: settings, icons: icons, logger: logger, cache: map[string]Icon{}}
}

func IconPath(size int) string {
	return config.APIPrefix + config.BrandingIconPrefix + strconv.Itoa(size) + config.BrandingIconSuffix
}

func (b *Branding) Manifest(ctx context.Context) Manifest {
	name := b.settings.String(ctx, KeyAppName)
	manifest := Manifest{
		ID: "/", Name: name, ShortName: name, Description: b.settings.String(ctx, KeySchoolName), Lang: config.ManifestLang,
		StartURL: "/", Scope: "/", Display: config.ManifestDisplay, ThemeColor: b.settings.String(ctx, KeyPrimaryColor),
		BackgroundColor: config.ManifestBackground,
	}
	for _, size := range config.PWAIconSizes {
		dimension := strconv.Itoa(size)
		manifest.Icons = append(manifest.Icons, ManifestIcon{
			Src: IconPath(size), Sizes: dimension + "x" + dimension, Type: config.IconContentType, Purpose: config.ManifestIconPurpose,
		})
	}
	return manifest
}

func (b *Branding) Icon(ctx context.Context, size int) (Icon, error) {
	if !slices.Contains(config.PWAIconSizes, size) {
		return Icon{}, fault.ErrNotFound
	}
	source := b.settings.String(ctx, KeyPWAIcon)
	if source == "" {
		source = b.settings.String(ctx, KeyLogo)
	}
	fill := b.settings.String(ctx, KeyPrimaryColor)
	key := source + "|" + fill + "|" + strconv.Itoa(size)
	b.mu.Lock()
	cached, ok := b.cache[key]
	b.mu.Unlock()
	if ok {
		return cached, nil
	}
	data, err := b.render(ctx, source, fill, size)
	if err != nil {
		return Icon{}, err
	}
	digest := sha256.Sum256([]byte(key))
	icon := Icon{Data: data, ETag: `"` + hex.EncodeToString(digest[:8]) + `"`}
	b.mu.Lock()
	if len(b.cache) >= config.IconCacheEntries {
		b.cache = map[string]Icon{}
	}
	b.cache[key] = icon
	b.mu.Unlock()
	return icon, nil
}

func (b *Branding) render(ctx context.Context, source, fill string, size int) ([]byte, error) {
	if id, err := uuid.Parse(source); err == nil {
		data, err := b.icons.RenderIcon(ctx, id, size)
		if err == nil {
			return data, nil
		}
		b.logger.WarnContext(ctx, "branding icon render failed", "error", err)
	}
	return solidIcon(size, fill)
}

func solidIcon(size int, hexColor string) ([]byte, error) {
	fill := color.RGBA{A: 255}
	if raw, err := hex.DecodeString(hexColor[min(1, len(hexColor)):]); err == nil && len(raw) == 3 {
		fill.R, fill.G, fill.B = raw[0], raw[1], raw[2]
	}
	canvas := image.NewRGBA(image.Rect(0, 0, size, size))
	for i := 0; i < len(canvas.Pix); i += 4 {
		canvas.Pix[i], canvas.Pix[i+1], canvas.Pix[i+2], canvas.Pix[i+3] = fill.R, fill.G, fill.B, fill.A
	}
	var out bytes.Buffer
	if err := png.Encode(&out, canvas); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
