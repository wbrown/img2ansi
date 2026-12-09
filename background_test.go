package img2ansi

import (
	"image"
	"image/color"
	"path/filepath"
	"testing"

	"github.com/wbrown/img2ansi/imageutil"
)

func TestBackgroundRequiresPalette(t *testing.T) {
	if _, err := NewRenderer().ResolveBackground(RGB{}); err == nil {
		t.Fatal("expected an error without a loaded palette")
	}
}

func TestBackgroundPalettes(t *testing.T) {
	// The path API writes debug images; keep those inside a test directory.
	t.Chdir(t.TempDir())
	for _, palette := range []string{"ansi16", "ansi256"} {
		t.Run(palette, func(t *testing.T) {
			requested := RGB{R: 31, G: 47, B: 63}
			r := NewRenderer(WithTargetWidth(8), WithBackground(requested))
			if err := r.LoadPalette(palette); err != nil {
				t.Fatal(err)
			}
			background, err := r.ResolveBackground(requested)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := r.bgAnsi.Get(background.toUint32()); !ok {
				t.Fatalf("resolved background %v is not in palette", background)
			}
			for _, candidate := range r.bgColors {
				if r.ColorMethod.Distance(requested, candidate) < r.ColorMethod.Distance(requested, background) {
					t.Fatal("background was not mapped to its nearest palette color")
				}
			}

			// Compare conversion of a transparent PNG against the exact opaque
			// image binary-alpha handling should produce, including faint alpha.
			src := image.NewNRGBA(image.Rect(0, 0, 16, 8))
			for y := 0; y < 8; y++ {
				for x := 8; x < 16; x++ {
					src.SetNRGBA(x, y, color.NRGBA{R: 210, G: 100, B: 50, A: 1})
				}
			}
			input := filepath.Join(t.TempDir(), "input.png")
			opaque := filepath.Join(t.TempDir(), "opaque.png")
			if err := imageutil.SavePNG(src, input); err != nil {
				t.Fatal(err)
			}
			if err := imageutil.SavePNG(imageutil.WithOpaqueBackground(src, imageutil.RGB(background)), opaque); err != nil {
				t.Fatal(err)
			}
			got, err := r.ImageToANSI(input)
			if err != nil {
				t.Fatal(err)
			}
			r.Background = nil
			want, err := r.ImageToANSI(opaque)
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Fatal("binary-alpha conversion differs from an opaque reference")
			}

			// A fully transparent image must render as a uniform background.
			if err := imageutil.SavePNG(image.NewNRGBA(image.Rect(0, 0, 16, 8)), input); err != nil {
				t.Fatal(err)
			}
			r.Background = &requested
			_, err = r.renderAutoSized(input, func(blocks [][]BlockRune) []byte {
				for _, row := range blocks {
					for _, cell := range row {
						quad := getQuadrantsForRune(cell.Rune)
						for _, foreground := range []bool{quad.TopLeft, quad.TopRight, quad.BottomLeft, quad.BottomRight} {
							visible := cell.BG
							if foreground {
								visible = cell.FG
							}
							if visible != background {
								t.Errorf("transparent region rendered as %v, want %v", visible, background)
							}
						}
					}
				}
				return []byte("ok")
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
