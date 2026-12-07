package display

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Streak is a flickering flame beside a rolling day count.
func Streak(days int) ui.Element {
	c := ui.Current()
	if days < 0 {
		panic("display: Streak days must be non-negative")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center))
	return root.Children(func() {
		flame := ui.Icon(icon.Must("flame")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Warning))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		phase := root.Loop("flicker", 900*time.Millisecond, ui.Linear)
		pulse := phase * 2
		if pulse > 1 {
			pulse = 2 - pulse
		}
		scale := 1 + 0.08*pulse
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		flame.Style(s.ScaleX(scale), s.ScaleY(scale))
		// TODO(mygo 1.0): .FontSize(t.Rem(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(strconv.Itoa(days)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.25)))
	})
}
