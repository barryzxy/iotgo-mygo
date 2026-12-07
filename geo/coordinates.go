package geo

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CoordinatesOptions word the fields; Sides are N, S, E, W.
type CoordinatesOptions struct {
	Lat, Lng, Invalid, Copy, Copied string
	Sides                           [4]string
}

// dms words v as degrees, minutes and seconds.
func dms(v float64, pos, neg string) string {
	side := pos
	if v < 0 {
		side = neg
	}
	secs := int(math.Round(math.Abs(v) * 3600))
	return fmt.Sprintf("%d°%02d′%02d″%s", secs/3600, secs/60%60, secs%60, side)
}

// Coordinates edits a point as numbers; Copy cues Pop.
func Coordinates(at *Point, o CoordinatesOptions) (root, copy ui.Element) {
	c := ui.Current()
	def(&o.Lat, "Latitude")
	def(&o.Lng, "Longitude")
	def(&o.Invalid, "Enter a number from %s to %s")
	def(&o.Copy, "Copy")
	def(&o.Copied, "Copied")
	for i, d := range [4]string{"N", "S", "E", "W"} {
		def(&o.Sides[i], d)
	}
	if at == nil {
		panic("geo: Coordinates needs a point")
	}
	valid("Coordinates", o.Lat, *at)
	t := c.Theme()
	text := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	texts := ui.Local(root, "texts", func() [2]string { return [2]string{text(at.Lat), text(at.Lng)} })
	bad := ui.Local(root, "bad", func() [2]bool { return [2]bool{} })
	// A point set from outside rewrites both fields.
	last := ui.Local(root, "last", func() Point { return *at })
	if *at != *last {
		*texts, *bad, *last = [2]string{text(at.Lat), text(at.Lng)}, [2]bool{}, *at
	}
	root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("fields")
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3))).Children(func() {
			for i, label := range [2]string{o.Lat, o.Lng} {
				limit := [2]float64{85, 180}[i]
				c.Key(i)
				// TODO(mygo 1.0): .Basis(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.Basis(t.Space(40)), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(label).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					frame := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background))
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					frame.Border(1, frame.AnimateColor("ring", t.Border.Mix(t.Accent, unit(frame.FocusWithin())).Mix(t.Danger, unit(bad[i])), ui.Snappy))
					frame.Children(func() {
						// TODO(mygo 1.0): ui.TextInputBase takes a signal in 1.0, not a pointer: keep texts[i] in a *ui.Signal and pass it
						// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						in := ui.TextInputBase(&texts[i]).Label(label).Style(s.Font("monospace"), s.FontSize(t.Rem(0.84)), s.Grow(1), s.MinWidth(0))
						// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
						if in.Changed() {
							v, err := strconv.ParseFloat(strings.TrimSpace(texts[i]), 64)
							bad[i] = err != nil || !(v >= -limit && v <= limit)
							if !bad[i] {
								if i == 0 {
									at.Lat = v
								} else {
									at.Lng = v
								}
								*last = *at
							}
							root.SetChanged()
							kit.Log("Coordinates", "edited", "field", i, "runes", utf8.RuneCountInString(texts[i]), "valid", !bad[i])
						}
					})
					// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					if bad[i] {
						c.Key("bad")
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Textf(o.Invalid, text(-limit), text(limit)).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.Danger), s.Width(s.Fill))
					}
				})
			}
		})
		c.Key("foot")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			glyph("map-pin", 14).Style(s.TextColor(s.Palette.Accent))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(dms(at.Lat, o.Sides[0], o.Sides[1])).Style(s.Font("monospace"), s.FontSize(t.Rem(0.76)), s.NoShrink(true), s.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(dms(at.Lng, o.Sides[2], o.Sides[3])).Style(s.Font("monospace"), s.FontSize(t.Rem(0.76)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			value := text(at.Lat) + "," + text(at.Lng)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			copy = kit.Press(ui.ButtonBase().Label(o.Copy).Style(s.Direction(s.Horizontal), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border)))
			copy.Background(copy.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(copy.Hovered())), ui.Snappy))
			done := ui.Local(copy, "until", func() time.Time { return time.Time{} })
			held := ui.Local(copy, "held", func() string { return "" })
			if copy.Clicked() {
				c.WriteClipboard(value)
				*done, *held = c.Now().Add(2*time.Second), value
				sound.Play(sound.Pop)
				kit.Log("Coordinates", "copied")
			}
			copied := c.Now().Before(*done) && *held == value
			if copied {
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
				c.After(done.Sub(c.Now()))
			}
			copy.Children(func() {
				shown, mark := o.Copy, "copy"
				if copied {
					shown, mark = o.Copied, "check"
				}
				glyph(mark, 12).ContentTransition(ui.ContentTransition{})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(shown).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	return root, copy
}
