// presets.go holds named seed palettes built on Scheme.
package tonal

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Preset is a named seed.
)

type Preset struct {
	Name string
	Seed s.Color
}

// presets are curated seeds readable in light and dark.
var presets = []Preset{
	{"indigo", s.RGB(79, 70, 229)},
	{"blue", s.RGB(37, 99, 235)},
	{"sky", s.RGB(2, 132, 199)},
	{"teal", s.RGB(13, 148, 136)},
	{"emerald", s.RGB(5, 150, 105)},
	{"amber", s.RGB(217, 119, 6)},
	{"orange", s.RGB(234, 88, 12)},
	{"rose", s.RGB(225, 29, 72)},
	{"violet", s.RGB(124, 58, 237)},
	{"slate", s.RGB(71, 85, 105)},
}

// Presets returns the built-in seeds in display order.
func Presets() []Preset { return append([]Preset(nil), presets...) }

// ByName finds a preset by its id.
func ByName(name string) (Preset, bool) {
	for _, p := range presets {
		if p.Name == name {
			return p, true
		}
	}
	return Preset{}, false
}

// LightNamed builds a light theme from a named seed.
func LightNamed(name string) (*ui.Theme, bool) {
	p, ok := ByName(name)
	if !ok {
		return nil, false
	}
	return Light(p.Seed), true
}

// DarkNamed builds a dark theme from a named seed.
func DarkNamed(name string) (*ui.Theme, bool) {
	p, ok := ByName(name)
	if !ok {
		return nil, false
	}
	return Dark(p.Seed), true
}
