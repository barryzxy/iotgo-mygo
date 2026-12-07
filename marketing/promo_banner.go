package marketing

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PromoBannerOptions word the strip; Copy takes the code.
type PromoBannerOptions struct{ Copy, Copied string }

// PromoBanner is a promo strip whose code copies; cue Pop.
func PromoBanner(text, code string, o PromoBannerOptions) (root, copy ui.Element) {
	c := ui.Current()
	def(&o.Copy, "Copy code %s")
	def(&o.Copied, "Copied")
	if strings.TrimSpace(text) == "" || strings.TrimSpace(code) == "" {
		panic(fmt.Sprintf("marketing: PromoBanner %q needs text and a code", code))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(4)), s.Radius(t.Radius*1.5), s.Background(s.Palette.
		Accent), s.TextColor(s.Palette.
		AccentText)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: -t.Space(2)}, 0).Children(func() {
		// TODO(mygo 1.0): .Basis(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Grow(1), s.Basis(t.Space(40)), s.MinWidth(0), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			glyph("ticket", 18)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
		})
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("code")
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		copy = kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Copy, code)).Style(s.Direction(s.Horizontal), s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.BorderStyle(s.Dashed)))
		hover := copy.AnimateTo("hover", unit(copy.Hovered()), ui.Snappy)
		copy.Background(s.Palette.AccentText.Alpha(0.12+0.12*hover)).Border(1, s.Palette.AccentText.Alpha(0.7))
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		done := ui.Local(copy, "until", func() time.Time { return time.Time{} })
		held := ui.Local(copy, "held", func() string { return "" })
		if copy.Clicked() {
			c.WriteClipboard(code)
			*done, *held = c.Now().Add(2*time.Second), code
			sound.Play(sound.Pop)
			kit.Log("PromoBanner", "copied")
		}
		copied := c.Now().Before(*done) && *held == code
		if copied {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
			c.After(done.Sub(c.Now()))
		}
		copy.Children(func() {
			shown, mark := code, "copy"
			if copied {
				shown, mark = o.Copied, "check"
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(shown).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			glyph(mark, 14).ContentTransition(ui.ContentTransition{})
		})
	})
	return root, copy
}
