package content

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PrintBarOptions word the actions.
type PrintBarOptions struct{ Print, Share, Copied string }

// PrintBar offers print and copy-link actions; cue Tap.
func PrintBar(link string, o PrintBarOptions) (root, print, share ui.Element) {
	c := ui.Current()
	def(&o.Print, "Print")
	def(&o.Share, "Copy link")
	def(&o.Copied, "Link copied")
	if strings.TrimSpace(link) == "" {
		panic(fmt.Sprintf("content: PrintBar %q needs a link", o.Share))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleToolbar)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	pill := func(label string) ui.Element {
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)))
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(b.Hovered())) }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		return b
	}
	root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("print")
		print = pill(o.Print)
		print.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("printer", 14)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Print).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
			})
		})
		print.OnClick(func() {
			sound.Play(sound.Tap)
			kit.Log("PrintBar", "print")
		})
		c.Key("share")
		share = pill(o.Share)
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		until := ui.Local(share, "until", func() time.Time { return time.Time{} })
		held := ui.Local(share, "held", func() string { return "" })
		share.OnClick(func() {
			c.WriteClipboard(link)
			*until, *held = c.Now().Add(2*time.Second), link
			sound.Play(sound.Tap)
			kit.Log("PrintBar", "copied")
		})
		copied := c.Now().Before(*until) && *held == link
		if copied {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
			c.After(until.Sub(c.Now()))
		}
		share.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				shown, mark, ink := o.Share, "link", s.Palette.Text
				if copied {
					shown, mark, ink = o.Copied, "check", s.Palette.Success
				}
				glyph(mark, 14).Style(s.TextColor(ink)).ContentTransition(ui.ContentTransition{})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(shown).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true)).
					ContentTransition(ui.ContentTransition{})
			})
		})
	})
	return root, print, share
}
