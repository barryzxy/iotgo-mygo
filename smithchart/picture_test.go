package smithchart

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"
)

// painted counts the pixels of one color in a box of the picture, which is
// how a line drawn in the wrong place is caught without a person looking.
func painted(img *image.RGBA, x, y, w, h int, c s.Color) int {
	n := 0
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			if isColor(img.RGBAAt(px, py), c) {
				n++
			}
		}
	}
	return n
}

// isColor says whether a painted pixel is that color at all of it.
func isColor(p color.RGBA, c s.Color) bool {
	return p.A == 255 && p.R == c.R && p.G == c.G && p.B == c.B
}

// paintedBlend counts the pixels that are the color partway over what it
// crossed, which is how a turned figure is found at all: laid along the tangent
// rather than on the pixel grid, its glyphs are anti-aliased into blends of
// their color with the face behind them, and hardly one pixel of them is pure.
func paintedBlend(img *image.RGBA, x, y, w, h int, c, over s.Color) int {
	n := 0
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			p := img.RGBAAt(px, py)
			if p.A != 255 {
				continue
			}
			between, inked := true, 0
			for _, ch := range []struct{ got, from, to uint8 }{
				{p.R, over.R, c.R}, {p.G, over.G, c.G}, {p.B, over.B, c.B},
			} {
				lo, hi := int(ch.from), int(ch.to)
				if lo > hi {
					lo, hi = hi, lo
				}
				if v := int(ch.got); v < lo-2 || v > hi+2 {
					between = false
				}
				d := int(ch.got) - int(ch.from)
				if d < 0 {
					d = -d
				}
				inked = max(inked, d)
			}
			if between && inked > 16 {
				n++
			}
		}
	}
	return n
}

func saveShot(t *testing.T, dir, name string, img image.Image) {
	t.Helper()
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func colorRGBA(c s.Color, r, g, b, a uint8) bool {
	return c.R == r && c.G == g && c.B == b && c.A == a
}
