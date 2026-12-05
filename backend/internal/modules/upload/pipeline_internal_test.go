package upload

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/davidbyttow/govips/v2/vips"
)

func spooledPNG(t *testing.T, width, height int) *spooled {
	t.Helper()
	canvas := image.NewRGBA(image.Rect(0, 0, width, height))
	for x := range width {
		canvas.Set(x, x%height, color.RGBA{R: 200, A: 255})
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, canvas); err != nil {
		t.Fatal(err)
	}
	file, err := spool(&buf, int64(buf.Len())+1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(file.Close)
	return file
}

func TestReencodeShrinksLargeImages(t *testing.T) {
	file := spooledPNG(t, 2000, 1000)
	encoded, err := reencodeImage(context.Background(), file, imageOptions{maxPixels: 800, quality: 80})
	if err != nil {
		t.Fatal(err)
	}
	result, err := vips.NewImageFromBuffer(encoded)
	if err != nil {
		t.Fatal(err)
	}
	defer result.Close()
	if result.Width() != 800 || result.Height() != 400 {
		t.Fatalf("expected 800x400, got %dx%d", result.Width(), result.Height())
	}
}

func TestReencodeKeepsSmallImages(t *testing.T) {
	file := spooledPNG(t, 300, 200)
	encoded, err := reencodeImage(context.Background(), file, imageOptions{maxPixels: 800, quality: 80})
	if err != nil {
		t.Fatal(err)
	}
	result, err := vips.NewImageFromBuffer(encoded)
	if err != nil {
		t.Fatal(err)
	}
	defer result.Close()
	if result.Width() != 300 || result.Height() != 200 {
		t.Fatalf("small images must not be enlarged, got %dx%d", result.Width(), result.Height())
	}
}

func TestReencodeWaitsForSlot(t *testing.T) {
	for range cap(encodeSlots) {
		encodeSlots <- struct{}{}
	}
	defer func() {
		for range cap(encodeSlots) {
			<-encodeSlots
		}
	}()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := reencodeImage(ctx, spooledPNG(t, 10, 10), imageOptions{maxPixels: 800, quality: 80})
	if err == nil || !strings.Contains(err.Error(), "canceled") {
		t.Fatalf("expected cancellation while slots are busy, got %v", err)
	}
}
