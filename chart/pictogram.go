package chart

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PictogramOptions tune a Pictogram.
type PictogramOptions struct {
	// Per is one icon's value; zero gives 1.
	Per float64
	// Format prints a value; "%g" when empty.
	Format string
}

// Pictogram fills a row of icons per name.
func Pictogram(label string, names []string, vs []float64, glyph string, at *int, o PictogramOptions) ui.Element {
	c := ui.Current()
	values("Pictogram", label, names, vs)
	finite("Pictogram", label, o.Per)
	if o.Per < 0 {
		panic(fmt.Sprintf("chart: Pictogram %q per must not be negative", label))
	}
	if o.Per == 0 {
		o.Per = 1
	}
	most := 0
	for _, v := range vs {
		if v < 0 {
			panic(fmt.Sprintf("chart: Pictogram %q values must not be negative", label))
		}
		most = max(most, int(math.Ceil(v/o.Per)))
	}
	if most > 100 {
		panic(fmt.Sprintf("chart: Pictogram %q needs 100 icons a row at most; raise Per", label))
	}
	chosen("Pictogram", label, at, len(names))
	picked := sel(at)
	def(&o.Format, "%g")
	svg := icon.Must(glyph)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		for i, v := range vs {
			rowAt := i
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			full := int(math.Round(v / o.Per))
			tip := names[i] + ": " + fmt.Sprintf(o.Format, v)
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := kit.Press(ui.ButtonBase().Label(tip).Tooltip(tip).Style(s.Width(s.Fill), s.Justify(s.Start), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)))
			row.Checked(func() bool { return picked.Get() == rowAt })
			// The row keeps its own hover signal; the shade is a binding that
			// reads hover and the pick, so either rides through without a
			// rebuild.
			hover := ui.NewSignal(false)
			row.OnHover(func(in bool) { hover.Set(in) })
			row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return s.Palette.SurfaceHover.Alpha(unit(hover.Get() || picked.Get() == rowAt))
			}, ui.Snappy).Get)).Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(names[i]).Style(s.Width(t.Space(20)), s.NoShrink(true), s.NoWrap(true))
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Wrap(true), s.Gap(t.Space(0.5))).Children(func() {
					for k := range most {
						// The ink dims the other rows' glyphs while one is
						// picked, off a binding that reads picked.
						glyphBox := ui.Icon(svg).Style(s.Width(t.Space(4)), s.Height(t.Space(4)))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						glyphAt := k
						glyphBox.Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
							if glyphAt >= full {
								return s.Palette.Border
							}
							ink := tone(t, rowAt)
							if at := picked.Get(); at >= 0 && at != rowAt {
								ink = ink.Alpha(0.4)
							}
							return ink
						}, ui.Snappy).Get))
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(glyphBox, s.Transform{Scale: 0.4}, time.Duration(k)*20*time.Millisecond)
					}
				})
			})
			row.OnClick(func() {
				choose(root, picked, i, "Pictogram")
			})
		}
	})
}
