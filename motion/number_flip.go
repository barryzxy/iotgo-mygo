package motion

import (
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberFlipOptions tune a NumberFlip.
type NumberFlipOptions struct {
	// Value is shown as given; the caller formats separators, sign, unit.
	Value string
	// Role picks the type scale; the zero value is body text.
	Role theme.Role
	// Color is the ink; alpha zero inherits the foreground.
	Color style.Color
	// Label is the accessible name; Value when empty.
	Label string
}

// NumberFlip rolls a value to a new one: differing characters slide, those
// that stay staying, the rest crossfade. At rest it is plain text, read once.
func NumberFlip(o NumberFlipOptions) ui.Element {
	name := o.Label
	if name == "" {
		name = o.Value
	}
	root := ui.Row().Style(style.MinWidth(0)).Role(ui.RoleText).Label(name)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	shown := ui.Local(root, "shown", func() string { return o.Value })
	down := ui.Local(root, "down", func() bool { return false })
	if *shown != o.Value {
		*down, *shown = flipFell(o.Value, *shown), o.Value
	}
	anim := theme.Anim(theme.MotionRoll)
	return root.Children(func() {
		txt := theme.Style(o.Role).Apply(ui.Text(o.Value))
		txt = txt.FontFeatures("tnum").AccessHidden(true).Style(style.SingleLine(true))
		if o.Color.A != 0 {
			txt = txt.Style(style.TextColor(o.Color))
		}
		txt.ContentTransition(ui.ContentTransition{Numeric: true, Down: *down, Animation: &anim})
	})
}

// flipFell reports whether the new value reads smaller than the old one.
func flipFell(now, was string) bool {
	a, aok := flipParse(now)
	b, bok := flipParse(was)
	return aok && bok && a < b
}

// flipParse reads digits, a sign and a point out of a formatted string.
func flipParse(s string) (float64, bool) {
	s = strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r == '.' || r == '-' {
			return r
		}
		return -1
	}, s)
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil
}
