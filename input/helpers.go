package input

import (
	"math"
	"strings"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// finite reports whether v is finite.
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// asciiDigits keeps only ASCII digits.
func asciiDigits(s string) string {
	var out strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			out.WriteRune(r)
		}
	}
	return out.String()
}

// changed propagates an input's Changed to its wrapper.
func changed(root, input ui.Element) bool {
	if !input.Changed() {
		return false
	}
	root.SetChanged()
	sound.Play(sound.Tick)
	return true
}

// numberBase is the row holding a number and its arrows.
func numberBase() ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Row().Style(style.Align(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Background))
}
