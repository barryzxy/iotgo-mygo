package desktop

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UnifiedToolbarOptions word the toolbar.
type UnifiedToolbarOptions struct{ Subtitle, Placeholder, Back, Forward string }

// UnifiedToolbar has nav, a title and search; cue Tap.
func UnifiedToolbar(title string, query *string, o UnifiedToolbarOptions) (root, back, forward ui.Element) {
	c := ui.Current()
	def(&o.Placeholder, "Search")
	def(&o.Back, "Back")
	def(&o.Forward, "Forward")
	if strings.TrimSpace(title) == "" || query == nil {
		panic(fmt.Sprintf("desktop: UnifiedToolbar %q needs a title and a query", title))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.Background(s.Palette.
		SurfaceHover), s.BorderColor(s.Palette.
		Border), s.BorderWidth(0, 0, 1, 0)).Role(ui.RoleToolbar)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: -t.Space(1)}, 0)
	root.Children(func() {
		lights(true)
		nav := func(label, mark string) ui.Element {
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(1)), s.Radius(t.Radius)))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Background(b.AnimateColor("bg", s.Palette.Border.Alpha(0.6*unit(b.Hovered())), ui.Snappy))
			b.Children(func() { glyph(mark, 16).Style(s.TextColor(s.Palette.TextMuted)) })
			b.OnClick(func() {
				sound.Play(sound.Tap)
				kit.Log("UnifiedToolbar", "nav", "to", label)
			})
			return b
		}
		ui.Row().Style(s.NoShrink(true)).Children(func() {
			back = nav(o.Back, "chevron-left")
			forward = nav(o.Forward, "chevron-right")
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(title).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			if o.Subtitle != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Subtitle).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			}
		})
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("search")
		// TODO(mygo 1.0): .Basis(t.Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MinWidth(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		frame := ui.Row().Style(s.Basis(t.Space(44)), s.Shrink(1), s.MinWidth(t.Space(20)), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
			Background))
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		frame.Border(1, frame.AnimateColor("ring", t.Border.Mix(t.Accent, unit(frame.FocusWithin())), ui.Snappy))
		frame.Children(func() {
			glyph("search", 14).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextInputBase(query).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if in.Changed() {
				root.SetChanged()
				kit.Log("UnifiedToolbar", "query", "runes", utf8.RuneCountInString(*query))
			}
		})
	})
	return root, back, forward
}
