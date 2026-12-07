package devtools

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QueryOptions word the editor; Line and Lines take a count.
type QueryOptions struct{ Title, Database, Placeholder, Run, Line, Lines string }

// Query edits SQL; blank SQL never runs; cue Tap.
func Query(sql *string, o QueryOptions) (root, run ui.Element) {
	c := ui.Current()
	def(&o.Title, "Query")
	if sql == nil {
		panic(fmt.Sprintf("devtools: Query %q needs SQL state", o.Title))
	}
	def(&o.Placeholder, "SELECT * FROM orders LIMIT 10;")
	def(&o.Run, "Run")
	def(&o.Line, "%d line")
	def(&o.Lines, "%d lines")
	t := c.Theme()
	root = card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("square-terminal", o.Title, func() {
			if o.Database != "" {
				kit.Chip(o.Database, s.Palette.Accent)
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.SurfaceHover.Alpha(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		frame := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)), s.Background(s.Palette.SurfaceHover.Alpha(0.5)))
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		frame.Style(s.BorderWidth(0, 0, 1, 0)).Style(s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
		frame.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextAreaBase(sql).Placeholder(o.Placeholder).
				Lines(4, 10).Label(o.Title).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Width(s.Fill))
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			in.OnChange(func() {
				root.SetChanged()
				kit.Log("Query", "edited", "runes", utf8.RuneCountInString(*sql))
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3))).Children(func() {
			n := strings.Count(*sql, "\n") + 1
			format := o.Lines
			if n == 1 {
				format = o.Line
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(format, n)).Style(s.FontSize(t.Rem(0.72)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			blank := strings.TrimSpace(*sql) == ""
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			run = kit.Press(ui.ButtonBase().Label(o.Run).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.NoShrink(true)).Disabled(blank))
			run.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(run.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
			run.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("play", 14)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Run).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			run.OnClick(func() {
				if !blank {
					sound.Play(sound.Tap)
					kit.Log("Query", "run", "runes", utf8.RuneCountInString(*sql))
				}
			})
		})
	})
	return root, run
}
