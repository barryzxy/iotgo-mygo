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
	t := ui.Untrack(c.Theme)
	root = ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleToolbar)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	pill := func(label string) ui.Element {
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)))
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		return b
	}
	root.Children(func() {
		print = pill(o.Print)
		print.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("printer", 14)
				ui.Text(o.Print).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
			})
		}).Key("print")

		print.OnClick(func() {
			sound.Play(sound.Tap)
			kit.Log("PrintBar", "print")
		})

		share = pill(o.Share)
		// 「已复制」只认这一条链接：点一次亮两秒，到点由 After 落回原样，重复点先撤旧的计时。
		held := ui.NewSignal("")
		var clear func()
		share.OnClick(func() {
			c.WriteClipboard(link)
			held.Set(link)
			if clear != nil {
				clear()
			}
			clear = c.After(2*time.Second, func() { held.Set("") })
			sound.Play(sound.Tap)
			kit.Log("PrintBar", "copied")
		})
		share.Children(func() {
			// 字与图标整支重建：1.0 里换文案换图标都走 ui.Dynamic，读的是复制状态。
			ui.Dynamic(func() {
				shown, mark, ink := o.Share, "link", s.Palette.Text
				if held.Get() == link {
					shown, mark, ink = o.Copied, "check", s.Palette.Success
				}
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph(mark, 14).Style(s.TextColor(ink)).ContentTransition(ui.ContentTransition{})
					ui.Text(shown).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true)).
						ContentTransition(ui.ContentTransition{})
				})
			})
		})
	})
	return root, print, share
}
