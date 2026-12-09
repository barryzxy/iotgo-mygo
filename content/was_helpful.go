package content

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Helpful is a page vote.
type Helpful int

// Votes.
const (
	Unrated Helpful = iota
	Helped
	NotHelped
)

// WasHelpfulOptions word the question and answers.
type WasHelpfulOptions struct{ Question, Yes, No, Thanks string }

// WasHelpful asks yes or no about a page; cue Pop.
func WasHelpful(vote *Helpful, o WasHelpfulOptions) ui.Element {
	c := ui.Current()
	def(&o.Question, "Was this page helpful?")
	def(&o.Yes, "Yes")
	def(&o.No, "No")
	def(&o.Thanks, "Thanks for the feedback.")
	if vote == nil || *vote < Unrated || *vote > NotHelped {
		panic(fmt.Sprintf("content: WasHelpful %q needs a known vote", o.Question))
	}
	t := ui.Untrack(c.Theme)
	// 视图只装配一次：投过哪一票是信号，按钮、图标与致谢那行都读它换装。
	v := ptrValue(vote, "vote")
	root := card().Style(s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad())).Role(ui.RoleGroup)
	return root.Children(func() {
		line := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center))
		seen := line.LayoutBounds().W
		kit.Settle(line, []float32{seen}, func() []float32 { return []float32{line.LayoutBounds().W} })
		// Labels get the line less pill padding and icon.
		room := t.Space(30)
		if seen > 0 {
			room = max(t.Space(6), seen-t.Space(10))
		}
		line.Children(func() {
			ui.Text(o.Question).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Grow(1), s.Basis(t.Space(40)), s.MinWidth(0))
			ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2)), s.MinWidth(0), s.MaxWidth(max(seen, t.Space(30)))).Children(func() {
				for _, a := range [2]struct {
					v          Helpful
					text, mark string
				}{{Helped, o.Yes, "thumbs-up"}, {NotHelped, o.No, "thumbs-down"}} {
					on := func() bool { return v.Get() == a.v }
					ink := s.Palette.Success
					if a.v == NotHelped {
						ink = s.Palette.Danger
					}
					b := kit.Press(ui.ButtonBase().Label(a.text).Checked(on).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)))
					bHot := kit.Hover(
						b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(ink.Alpha(0.14), unit(on()))
					}, ui.Snappy).Get))
					b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(ink, unit(on())) }, ui.Snappy).Get))
					b.Children(func() {
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							// 图标在选中时飞入一次：Show 翻转时会清组重建，所以两支各画一颗，
							// 图标元素不留到另一支去复用。
							// 这两处读 on 交给颜色属性自己跟：装配时读一次的话，勾选的墨色
							// 会一直停在装配那一刻，要等 Show 重建才换。
							inkOf := func() s.Color { return t.TextMuted.Mix(ink, unit(on())) }
							mk := func() ui.Element {
								return glyph(a.mark, 14).Style(s.TextColor(inkOf))
							}
							ui.Show(on, func() { kit.Arrive(mk(), s.Transform{Scale: 0.5, Rotate: -20}, 0) }, func() { mk() })
							ui.Text(a.text).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(func() s.Color { return t.Text.Mix(ink, unit(on())) }), s.NoShrink(true), s.MaxWidth(room), s.SingleLine(true))
						})
					})
					b.OnClick(func() {
						if !on() {
							v.Set(a.v)
							root.SetChanged()
							sound.Play(sound.Pop)
							kit.Log("WasHelpful", "vote", "value", int(a.v))
						}
					})
				}
			}).Key("answers")
		})
		ui.Show(func() bool { return v.Get() != Unrated }, func() {
			kit.Arrive(kit.Muted(o.Thanks).Style(s.FontSize(t.Rem(0.78)), s.Width(s.Fill), s.Wrap(true)), s.Transform{Y: t.Space(1)}, 0).Key("thanks")
		})
	})
}
