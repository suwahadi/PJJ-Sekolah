package setting

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"
)

func TestDefaultIconsAreBuiltInLogo(t *testing.T) {
	for _, size := range []int{192, 512} {
		icon, err := png.Decode(bytes.NewReader(defaultIcon(size)))
		if err != nil {
			t.Fatalf("%d icon is not a PNG: %v", size, err)
		}
		if bounds := icon.Bounds(); bounds.Dx() != size || bounds.Dy() != size {
			t.Fatalf("%d icon has bounds %v", size, bounds)
		}
		pixels := map[string]struct {
			x, y int
			want color.RGBA
		}{
			"background": {0, 0, color.RGBA{R: 18, G: 64, B: 60, A: 255}},
			"signal":     {size / 2, size * 205 / 512, color.RGBA{R: 244, G: 183, B: 64, A: 255}},
			"book":       {size * 180 / 512, size * 350 / 512, color.RGBA{R: 255, G: 247, B: 230, A: 255}},
		}
		for name, pixel := range pixels {
			got := color.RGBAModel.Convert(icon.At(pixel.x, pixel.y)).(color.RGBA)
			if got != pixel.want {
				t.Errorf("%d icon %s pixel is %v, want %v", size, name, got, pixel.want)
			}
		}
	}
}

func TestIconETagFollowsIconData(t *testing.T) {
	if iconETag(defaultIcon(192)) == iconETag([]byte("plain square")) {
		t.Fatal("different icon data must have different ETags")
	}
	if iconETag(defaultIcon(192)) != iconETag(bytes.Clone(defaultIcon(192))) {
		t.Fatal("unchanged icon data must keep its ETag")
	}
}
