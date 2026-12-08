package content

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PrevNextOptions word the two links.
type PrevNextOptions struct{ Prev, Next string }

// PrevNext steps to a neighboring page; cue Tap.
func PrevNext(pages []string, current *int, o PrevNextOptions) ui.Element {
	c := ui.Current()
	def(&o.Prev, "Previous")
	def(&o.Next, "Next")
	unique("PrevNext", pages)
	if len(pages) == 0 || current == nil || *current < 0 || *current >= len(pages) {
		panic(fmt.Sprintf("content: PrevNext needs pages and a current one, got %d pages", len(pages)))
	}
	t := ui.Untrack(c.Theme)
	// 视图只装配一次：邻居页名与可点的一侧都随当前页换，整组交给 ui.Dynamic 重画。
	cur := ptrInt(current)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3))).Role(ui.RoleToolbar)
	root.Children(func() {
		ui.Dynamic(func() {
			link := func(key string, to int, label, mark string, end bool) {
				if to < 0 || to >= len(pages) {
					ui.Box().Style(s.Grow(1), s.Basis(t.Space(40))).Key(key)
					return
				}
				b := kit.Press(ui.ButtonBase().Label(pages[to]).Style(s.Grow(1), s.Basis(t.Space(40)), s.MinWidth(0), s.Padding(t.Space(3), t.Space(4)), s.Radius(t.Radius*1.5))).Key(key)
				bHot := kit.
					Hover(b)

				hover := func() float32 { return unit(bHot.Get()) }
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, hover()) }, ui.Snappy).Get))
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, hover()) }, ui.Snappy).Get))
				shift := ui.AnimateTo(hover, ui.Snappy).Get
				b.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
						arrow := func() {
							dir := float32(1)
							if !end {
								dir = -1
							}
							// 悬停时箭头往外让一步：位移是样式属性，绑在悬停读数上。
							glyph(mark, 18).Style(s.TextColor(s.Palette.Accent),
								s.X(func() float32 { return dir * t.Space(1) * shift() }))
						}
						if !end {
							arrow()
						}
						align := s.Start
						if end {
							align = s.End
						}
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Align(align)).Children(func() {
							kit.Muted(label).Style(s.FontSize(t.Rem(0.72)), s.MaxWidth(t.Space(60)), s.SingleLine(true))
							ui.Text(pages[to]).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(align), s.SingleLine(true))
						})
						if end {
							arrow()
						}
					})
				})
				b.OnClick(func() {
					cur.Set(to)
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("PrevNext", "page", "index", to)
				})
			}
			// 邻居页名要在这一支里被读到：Peek 不算读，信号动了就没人重画。
			link("prev", cur.Get()-1, o.Prev, "chevron-left", false)
			link("next", cur.Get()+1, o.Next, "chevron-right", true)
		})
	})
	return root
}
