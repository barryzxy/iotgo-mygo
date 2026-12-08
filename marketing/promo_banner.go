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
	root = ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(4)), s.Radius(t.Radius*1.5), s.Background(s.Palette.
		Accent), s.TextColor(s.Palette.
		AccentText)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: -t.Space(2)}, 0).Children(func() {
		ui.Row().Style(s.Grow(1), s.Basis(t.Space(40)), s.MinWidth(0), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			glyph("ticket", 18)
			ui.Text(text).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
		})
		copy = kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Copy, code)).Style(s.Direction(s.Horizontal), s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.BorderStyle(s.Dashed))).Key("code")
		cHot := kit.Hover(copy)
		hover := ui.AnimateTo(func() float32 { return unit(cHot.Get()) }, ui.Snappy)
		copy.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.AccentText.Alpha(0.12 + 0.12*hover.Get()) }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.AccentText.Alpha(0.7)))
		// The copied flag is a signal: the view is assembled once, and the
		// label swaps when it moves, back again two seconds later.
		copied := ui.NewSignal(false)
		var cancel func()
		copy.OnClick(func() {
			c.WriteClipboard(code)
			copied.Set(true)
			sound.Play(sound.Pop)
			kit.Log("PromoBanner", "copied")
			if cancel != nil {
				cancel()
			}
			cancel = c.After(2*time.Second, func() { copied.Set(false) })
		})
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
		copy.Children(func() {
			ui.Show(copied.Get, func() {
				ui.Text(o.Copied).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
				glyph("check", 14).ContentTransition(ui.ContentTransition{})
			}, func() {
				ui.Text(code).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
				glyph("copy", 14).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	return root, copy
}
