package imageutil

import (
	"image"
	"image/color"
	"path/filepath"
	"testing"
)

func TestWithOpaqueBackground(t *testing.T) {
	src := image.NewNRGBA(image.Rect(5, 7, 8, 8))
	src.SetNRGBA(5, 7, color.NRGBA{R: 255, G: 17, B: 9, A: 0})
	src.SetNRGBA(6, 7, color.NRGBA{R: 123, G: 45, B: 67, A: 1})
	src.SetNRGBA(7, 7, color.NRGBA{R: 23, G: 145, B: 167, A: 255})
	background := RGB{R: 10, G: 20, B: 30}
	dst := WithOpaqueBackground(src, background)
	want := []RGB{background, {R: 123, G: 45, B: 67}, {R: 23, G: 145, B: 167}}
	for x, expected := range want {
		if got := dst.GetRGB(x, 0); got != expected {
			t.Errorf("pixel %d: got %v, want %v", x, got, expected)
		}
		if dst.RGBAAt(x, 0).A != 255 {
			t.Errorf("pixel %d is not opaque", x)
		}
	}
	if src.NRGBAAt(6, 7).A != 1 {
		t.Fatal("source was modified")
	}
}

func TestLoadImageWithBackground(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	src.SetNRGBA(0, 0, color.NRGBA{R: 200, G: 100, B: 50, A: 1})
	path := filepath.Join(t.TempDir(), "alpha.png")
	if err := SavePNG(src, path); err != nil {
		t.Fatal(err)
	}
	bg := RGB{R: 12, G: 34, B: 56}
	got, err := LoadImageWithBackground(path, bg)
	if err != nil {
		t.Fatal(err)
	}
	if got.GetRGB(0, 0) != (RGB{R: 200, G: 100, B: 50}) || got.GetRGB(1, 0) != bg {
		t.Fatalf("PNG lost binary-alpha colors: %v, %v", got.GetRGB(0, 0), got.GetRGB(1, 0))
	}
}

func TestWithOpaqueBackground16BitAlpha(t *testing.T) {
	src := image.NewNRGBA64(image.Rect(0, 0, 1, 1))
	src.SetNRGBA64(0, 0, color.NRGBA64{R: 0xabcd, G: 0x1234, B: 0x5678, A: 1})
	got := WithOpaqueBackground(src, RGB{}).GetRGB(0, 0)
	if got != (RGB{R: 0xab, G: 0x12, B: 0x56}) {
		t.Fatalf("nonzero 16-bit alpha lost source color: %v", got)
	}
}
