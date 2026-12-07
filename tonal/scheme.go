// scheme.go maps a seed onto theme color roles.
package tonal

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// role chroma ceilings for the seed-derived families.
const (
	primaryChroma = 0.15
	neutralChroma = 0.005
	variantChroma = 0.02
)

// Scheme returns a theme seeded from a color.
func Scheme(base *ui.Theme, seed s.Color) *ui.Theme {
	if base == nil {
		base = ui.LightTheme()
	}
	t := *base
	if t.Dark {
		t.Background = At(seed, neutralChroma, 6)
		t.Surface = At(seed, neutralChroma, 12)
		t.SurfaceHover = At(seed, neutralChroma, 18)
		t.SurfacePressed = At(seed, neutralChroma, 24)
		t.Border = At(seed, variantChroma, 40)
		t.Text = At(seed, neutralChroma, 92)
		t.TextMuted = At(seed, variantChroma, 72)
		t.Inverse = At(seed, neutralChroma, 92)
		t.InverseText = At(seed, neutralChroma, 10)
		return theme.WithAccent(&t, At(seed, primaryChroma, 80))
	}
	t.Background = At(seed, neutralChroma, 99)
	t.Surface = At(seed, neutralChroma, 96)
	t.SurfaceHover = At(seed, neutralChroma, 91)
	t.SurfacePressed = At(seed, neutralChroma, 86)
	t.Border = At(seed, variantChroma, 80)
	t.Text = At(seed, neutralChroma, 10)
	t.TextMuted = At(seed, variantChroma, 40)
	t.Inverse = At(seed, neutralChroma, 20)
	t.InverseText = At(seed, neutralChroma, 95)
	return theme.WithAccent(&t, At(seed, primaryChroma, 40))
}

// Light returns a light theme seeded from a color.
func Light(seed s.Color) *ui.Theme { return Scheme(ui.LightTheme(), seed) }

// Dark returns a dark theme seeded from a color.
func Dark(seed s.Color) *ui.Theme { return Scheme(ui.DarkTheme(), seed) }
