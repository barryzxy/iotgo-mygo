package content

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FootnotesOptions word the list; Back names a back link.
type FootnotesOptions struct{ Title, Back string }

// Footnotes lists notes; every back click reports; cue Tap.
func Footnotes(notes []string, back *int, o FootnotesOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Notes")
	def(&o.Back, "Back to reference %d")
	if len(notes) == 0 || back == nil {
		panic(fmt.Sprintf("content: Footnotes %q needs notes and a back index", o.Title))
	}
	for i, n := range notes {
		if strings.TrimSpace(n) == "" {
			panic(fmt.Sprintf("content: Footnotes %q note %d is blank", o.Title, i+1))
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3), 0, 0, 0), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Role(ui.RoleList)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
		list.Children(func() {
			for i, n := range notes {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Role(ui.RoleListItem)
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Width(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(strconv.Itoa(i+1)).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(t.Space(5)), s.NoShrink(true), s.TextAlign(s.Center), s.Padding(t.Space(0.25), 0), s.Radius(999), s.Background(s.Palette.
						Accent.Alpha(0.1)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(s.Palette.Text.Alpha(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(n).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Text.Alpha(0.86)), s.LineHeight(1.5), s.Grow(1), s.MinWidth(0))
					// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Back, i+1)).Style(s.NoShrink(true), s.Padding(t.Space(0.75)), s.Radius(999)))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy))
					b.Children(func() {
						// TODO(mygo 1.0): .TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Accent, unit(b.Hovered())), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						glyph("corner-left-up", 14).Style(s.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Accent, unit(b.Hovered())), ui.Snappy)))
					})
					// TODO(mygo 1.0): this handler changes *back, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						*back = i
						root.SetChanged()
						sound.Play(sound.Tap)
						kit.Log("Footnotes", "back", "index", i)
					})
				})
			}
		})
	})
	return root
}
