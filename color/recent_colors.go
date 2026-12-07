package color

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RecentColorsOptions tune RecentColors.
type RecentColorsOptions struct {
	// Max caps the swatches shown; 8 when zero.
	Max int
	// Empty shows before any color is chosen.
	Empty string
}

// recentKey tells apart repeated colors by their order.
type recentKey struct {
	col s.Color
	n   int
}

// RecentColors shows colors newest first; a new one slides in.
func RecentColors(label string, colors []s.Color, value *s.Color, o RecentColorsOptions) ui.Element {
	c := ui.Current()
	if o.Max == 0 {
		o.Max = 8
	}
	if label == "" || value == nil || o.Max < 1 {
		panic("color: RecentColors needs a label, a color and Max >= 1")
	}
	def(&o.Empty, "No recent colors")
	t := c.Theme()
	size := t.Space(8)
	shown := colors[:min(len(colors), o.Max)]
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	slide := ui.ElementTransition{Enter: &ui.Motion{X: -size}, Exit: &ui.Motion{Scale: 0.6}}
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .MinHeight(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.MinHeight(size), s.Align(s.Center)).Label(label)
	return root.Children(func() {
		if len(shown) == 0 {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			kit.Muted(c.Key("empty"), o.Empty).Transition(kit.Enter)
			return
		}
		for i, col := range shown {
			c.Key(recentKey{col, i - slices.Index(shown, col)})
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(hexOf(col)).Tooltip(hexOf(col)).Size(size, size).Style(s.Padding(t.Space(0.5)), s.Radius(t.Radius)))
			ring := s.Palette.Accent.Alpha(0)
			if col == *value {
				ring = s.Palette.Accent
			}
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Border(2, b.AnimateColor("ring", ring, ui.Snappy)).Transition(slide).Children(func() {
				swatch(col, size-t.Space(1)-4, size-t.Space(1)-4)
			})
			if kit.Clicked(b, sound.Select) {
				*value = col
				root.SetChanged()
				kit.Log("RecentColors", "picked", "index", i)
			}
		}
	})
}
