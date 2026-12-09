package content

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LinkCardOptions dress the card; Host defaults to the URL's.
type LinkCardOptions struct{ Icon, Host string }

// LinkCard is a titled link with a description; cue Tap.
func LinkCard(title, text, link string, o LinkCardOptions) ui.Element {
	c := ui.Current()
	def(&o.Icon, "link")
	u, err := url.Parse(link)
	if strings.TrimSpace(title) == "" || err != nil || u.Scheme == "" {
		panic(fmt.Sprintf("content: LinkCard %q needs a title and an absolute url: %v", title, err))
	}
	def(&o.Host, u.Host)
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(title).Role(ui.RoleLink).Style(s.Width(s.Fill), s.Padding(t.Space(4)), s.Radius(t.Radius*1.5), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: s.Palette.Text.Alpha(0.06)})))
	bHot := kit.Hover(b)
	kit.Arrive(b, s.Transform{Y: t.Space(2)}, 0)
	// 悬停是事件，落成读数给底色、描边与位移用；读数要留成函数，否则装配时
	// 读的那一次就定死了。
	hover := func() float32 { return unit(bHot.Get()) }
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, 0.5*hover()) }, ui.Snappy).Get))
	b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, hover()) }, ui.Snappy).Get))
	shift := ui.AnimateTo(hover, ui.Snappy).Get
	b.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Start)).Children(func() {
			tile(o.Icon, s.Palette.Accent, t.Space(9))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
				ui.Text(title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill))
				if text != "" {
					kit.Muted(text).Style(s.FontSize(t.Rem(0.8)), s.LineHeight(1.5), s.Width(s.Fill), s.Wrap(true))
				}
				ui.Text(o.Host).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.Accent), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			})
			// 悬停时箭头向右上挪一点：位移是样式属性，两个轴各绑一份读数。
			// 墨色也交给属性自己跟（传取值函数），装配时读一次的话它不会随悬停变。
			glyph("arrow-up-right", 16).Style(s.TextColor(func() s.Color { return t.TextMuted.Mix(t.Accent, hover()) }),
				s.X(func() float32 { return t.Space(0.75) * shift() }),
				s.Y(func() float32 { return -t.Space(0.75) * shift() }))
		})
	})
	b.OnClick(func() {
		c.OpenURL(link)
		sound.Play(sound.Tap)
		kit.Log("LinkCard", "opened")
	})
	return b
}
