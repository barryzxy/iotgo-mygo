package schedule

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Calendar is one calendar and color index.
type Calendar struct {
	Name string
	Tint int
}

// CalendarListOptions word the list; Shown takes shown and total.
type CalendarListOptions struct{ Title, Shown string }

// CalendarList toggles calendar colors; cue Toggle.
func CalendarList(calendars []Calendar, visible *[]bool, o CalendarListOptions) ui.Element {
	c := ui.Current()
	if len(calendars) == 0 || visible == nil || len(*visible) != len(calendars) {
		panic("schedule: CalendarList needs calendars and visibility")
	}
	def(&o.Title, "My calendars")
	def(&o.Shown, "%d of %d")
	t := c.Theme()
	shown := 0
	seen := map[string]bool{}
	for i, calendar := range calendars {
		if calendar.Name == "" || calendar.Tint < 0 || calendar.Tint > 3 || seen[calendar.Name] {
			panic(fmt.Sprintf("schedule: CalendarList has an invalid or repeated calendar %q", calendar.Name))
		}
		seen[calendar.Name] = true
		if (*visible)[i] {
			shown++
		}
	}
	root := card()
	root.Children(func() {
		kit.CardHead("calendars", o.Title, func() { kit.Chip(fmt.Sprintf(o.Shown, shown, len(calendars)), s.Palette.TextMuted) })
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1)))
		list.Children(func() {
			for i, calendar := range calendars {
				ink, on := inks(t)[calendar.Tint], (*visible)[i]
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(calendar.Name)
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(calendar.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.7*unit(b.Hovered())), ui.Snappy))
				kit.Stagger(list, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Border(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						box := ui.Box().Size(t.Space(4.5), t.Space(4.5)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Space(1)), s.BorderWidth(1), s.BorderColor(ink), s.TextColor(s.Palette.
							AccentText))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						box.Background(box.AnimateColor("fill", ink.Alpha(unit(on)), ui.Snappy)).Children(func() {
							if on {
								c.Key("check")
								// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
								kit.Arrive(glyph("check", 12), s.Transform{Scale: 0.4}, 0)
							}
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Text, unit(on)), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(calendar.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Text, unit(on)), ui.Snappy)))
					})
				})
				// TODO(mygo 1.0): this handler changes (*visible)[i], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					(*visible)[i] = !on
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("CalendarList", "toggled", "index", i, "visible", !on)
				})
			}
		})
	})
	return root
}
