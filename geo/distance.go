package geo

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DistanceOptions dress the badge; zero Minutes hides the time.
type DistanceOptions struct {
	Icon, Time, Hours string
	Minutes           int
	Imperial          bool
	Units             Units
}

// Distance is a pill with distance and optional time.
func Distance(m float64, o DistanceOptions) ui.Element {
	c := ui.Current()
	def(&o.Icon, "navigation")
	def(&o.Time, "%d min")
	def(&o.Hours, "%d h %d min")
	o.Units.fill()
	meters("Distance", o.Icon, m)
	if o.Minutes < 0 {
		panic(fmt.Sprintf("geo: Distance %q needs minutes >= 0, got %d", o.Icon, o.Minutes))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999), s.Background(s.Palette.
		Accent.Alpha(0.1))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.9}, 0)
	return root.Children(func() {
		glyph(o.Icon, 14).Style(s.TextColor(s.Palette.Accent))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(span(m, o.Imperial, o.Units)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.NoShrink(true), s.MaxWidth(t.Space(28)), s.SingleLine(true))
		if o.Minutes > 0 {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("time")
			// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Size(t.Space(0.75), t.Space(0.75)).Style(s.NoShrink(true), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.5)))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.Accent, 0.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(duration(o.Minutes, o.Time, o.Hours)).Style(s.FontSize(t.Rem(0.78)), s.TextColor(t.Text.Mix(t.Accent, 0.4)), s.NoShrink(true), s.MaxWidth(t.Space(28)), s.SingleLine(true))
		}
	})
}
