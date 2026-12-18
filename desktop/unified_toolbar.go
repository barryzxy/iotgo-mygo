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

// UnifiedToolbarOptions 给工具条配文案。
type UnifiedToolbarOptions struct{ Subtitle, Placeholder, Back, Forward string }

// UnifiedToolbar has nav, a title and search; cue Tap.
func UnifiedToolbar(title string, query *string, o UnifiedToolbarOptions) (root, back, forward ui.Element) {
	def(&o.Placeholder, "Search")
	def(&o.Back, "Back")
	def(&o.Forward, "Forward")
	if strings.TrimSpace(title) == "" || query == nil {
		panic(fmt.Sprintf("desktop: UnifiedToolbar %q needs a title and a query", title))
	}
	t := theme()
	// 查询框两头都跟：用户敲键盘把值落到 *query，宿主从别处换 *query 时输入框的脸也要接住。
	// bind 只管件往宿主这一回，外写会停在装配那一刻的旧字；host 走 kit.MirrorPtr 的双向桥。
	typed := host(query)
	root = ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.Background(t.
		SurfaceHover), s.BorderColor(t.
		Border), s.BorderWidth(0, 0, 1, 0)).Role(ui.RoleToolbar)
	kit.Arrive(root, s.Transform{Y: -t.Space(1)}, 0)
	root.Children(func() {
		lights(true)
		nav := func(label, mark string) ui.Element {
			b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(1)), s.Radius(t.Radius)))
			bHot := kit.
				Hover(b)

			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Border.Alpha(0.6 * unit(bHot.Get())) }, ui.Snappy).Get))
			b.Children(func() { glyph(mark, 16).Style(s.TextColor(t.TextMuted)) })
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
			ui.Text(title).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			if o.Subtitle != "" {
				kit.Muted(o.Subtitle).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			}
		})
		frame := ui.Row().Style(s.Basis(t.Space(44)), s.Shrink(1), s.MinWidth(t.Space(20)), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius), s.Background(t.
			Background)).Key("search")
		frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
		frame.Children(func() {
			glyph("search", 14).Style(s.TextColor(t.TextMuted))
			in := ui.TextInputBase(typed).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
			in.OnChange(func() {
				root.SetChanged()
				kit.Log("UnifiedToolbar", "query", "runes", utf8.RuneCountInString(typed.Peek()))
			})
		})
	})
	return root, back, forward
}
