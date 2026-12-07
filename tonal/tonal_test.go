package tonal

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var seed = s.Hex("#6750A4")

// lum is a color's WCAG relative luminance.
func lum(c s.Color) float64 { return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B) }

// contrast is the WCAG ratio of a and b.
func contrast(a, b s.Color) float64 {
	x, y := lum(a), lum(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// Ramp lightness rises monotonically with its tone.
func TestRampMonotonic(t *testing.T) {
	prev := -1.0
	for _, col := range Palette(seed, 0.14) {
		if got := lum(col); got <= prev {
			t.Fatalf("luminance %v did not rise above %v", got, prev)
		} else {
			prev = got
		}
	}
}

// Tone zero is black and tone hundred is white.
func TestEndpoints(t *testing.T) {
	if lum(At(seed, 0.14, 0)) > 0.02 {
		t.Error("tone 0 is not near black")
	}
	if lum(At(seed, 0.14, 100)) < 0.95 {
		t.Error("tone 100 is not near white")
	}
}

// Mid ramp tones keep the seed hue.
func TestHuePreserved(t *testing.T) {
	_, _, want := oklch(seed)
	for _, tone := range []float64{40, 50, 60} {
		_, _, h := oklch(At(seed, 0.12, tone))
		if math.Abs(math.Mod(h-want+540, 360)-180) > 12 {
			t.Errorf("tone %v hue %v drifted from %v", tone, h, want)
		}
	}
}

// Fit pulls an out-of-gamut chroma back inside sRGB.
func TestGamutClamp(t *testing.T) {
	neon := s.RGB(255, 0, 200)
	_, wantCh, _ := oklch(neon)
	got := At(neon, 0.9, 50)
	if _, ch, _ := oklch(got); ch >= wantCh {
		t.Errorf("chroma %v not reduced below seed %v", ch, wantCh)
	}
}

// Light scheme keeps text and accent readable.
func TestSchemeLightContrast(t *testing.T) {
	th := Light(seed)
	if th.Dark {
		t.Error("light theme flagged dark")
	}
	if contrast(th.Text, th.Background) < 4.5 {
		t.Error("light body text below 4.5 on background")
	}
	if contrast(th.AccentText, th.Accent) < 3 {
		t.Error("light accent text below 3 on accent")
	}
}

// Dark scheme keeps text and accent readable.
func TestSchemeDarkContrast(t *testing.T) {
	th := Dark(seed)
	if !th.Dark {
		t.Error("dark theme flagged light")
	}
	if lum(th.Background) > 0.2 {
		t.Error("dark background is too light")
	}
	if contrast(th.Text, th.Background) < 4.5 {
		t.Error("dark body text below 4.5 on background")
	}
	if contrast(th.AccentText, th.Accent) < 3 {
		t.Error("dark accent text below 3 on accent")
	}
}

// Scheme leaves the base theme untouched.
func TestSchemeCopies(t *testing.T) {
	base := ui.LightTheme()
	before := base.Background
	Scheme(base, seed)
	if base.Background != before {
		t.Error("Scheme mutated the base theme")
	}
}
