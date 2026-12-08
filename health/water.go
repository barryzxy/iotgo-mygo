package health

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaterOptions word the card; Size is millilitres per glass.
type WaterOptions struct {
	Title, Of, Glass, Add string
	Size                  int
}

// Water fills glasses toward a goal; cue Pop.
func Water(glasses *int, goal int, o WaterOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Water")
	if o.Size == 0 {
		o.Size = 250
	}
	if glasses == nil || goal < 1 || goal > 12 || *glasses < 0 || *glasses > 12 || o.Size < 1 || o.Size > 2000 {
		panic(fmt.Sprintf("health: Water %q needs a goal and glasses of 0 to 12, and a glass of 1 to 2000 ml", o.Title))
	}
	def(&o.Of, "%s of %s ml")
	def(&o.Glass, "Glass %d")
	def(&o.Add, "Add a glass")
	t := ui.Untrack(c.Theme)
	num := numbers()
	// 杯数是宿主指针，也是这些件唯一的事实来源：镜像成信号后，格子点亮、水量文本、
	// 加号按钮的禁用都从它派生，Watch 负责把它抄回 *glasses。
	n := ptrInt(glasses)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	set := func(count int) {
		n.Set(count)
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("Water", "glasses", "count", count)
	}
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("droplets", s.Palette.Accent, t.Space(11))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				// 装配只跑一轮，喝下一杯时这行数字得自己跟着 n 走：把整段文本交给绑定，
				// kit.Numeric 收 ui.StringValue，传取值函数即可。
				kit.Numeric(func() string { return fmt.Sprintf(o.Of, num(n.Get()*o.Size), num(goal*o.Size)) }).
					Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		row := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5)))
		row.Children(func() {
			// 格子只在超过 goal 时才多出来一个，点亮却每刻都在发生：DynamicOn 的 key 取
			// max(goal, n)，只有格子数变了才重建，逐格点亮交给下面的绑定。
			ui.DynamicOn(func() int { return max(goal, n.Get()) }, func(slots int) {
				for i := range slots {
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Glass, i+1)).
						Checked(func() bool { return i < n.Get() }).
						Style(s.Width(t.Space(9)), s.Height(t.Space(12))).Style(s.NoShrink(true))).Key(i)
					// 水位与描边色都在绘制回调里读，Draw 不跟踪：动画值做一次、Peek 这一帧，
					// 再由 Effect 索要重绘；悬停只能由 OnHover 写进信号。
					hot := wireHover(b)
					level := ui.AnimateTo(func() float32 { return unit(i < n.Get()) }, ui.Bouncy)
					hover := ui.AnimateTo(func() float32 { return unit(hot.Get()) }, ui.Snappy)
					b.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						var glass ui.Path
						inset := r.W * 0.12
						glass.MoveTo(r.X+inset*0.5, r.Y+r.H*0.08).LineTo(r.X+r.W-inset*0.5, r.Y+r.H*0.08).
							LineTo(r.X+r.W-inset, r.Y+r.H*0.94).LineTo(r.X+inset, r.Y+r.H*0.94)
						glass.Close()
						fill := r.H * 0.86 * max(0, min(1, level.Peek()))
						p.Clip(ui.Rect{X: r.X, Y: r.Y + r.H*0.94 - fill, W: r.W, H: fill}, 0, func() { p.FillPath(&glass, s.Palette.Accent.Alpha(0.75)) })
						p.StrokePath(&glass, t.Space(0.5), t.Border.Mix(t.Accent, 0.4+0.6*hover.Peek()))
					}))
					ui.Effect(func() { level.Get(); hover.Get(); b.Repaint() })
					// 点下去是「这一格空就填到它，满就倒回它」：读的是点击时的杯数，
					// 不是装配那轮定下的旧值。
					b.OnClick(func() {
						if i < n.Get() {
							set(i)
						} else {
							set(i + 1)
						}
					})
				}
			})
		})
		add := kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Width(s.Fill), s.Padding(t.Space(2), 0), s.Radius(999)).
			Disabled(func() bool { return n.Get() >= 12 })).Key("add")
		hotAdd := wireHover(add)
		add.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return s.Palette.Accent.Alpha(0.1).Mix(s.Palette.Accent.Alpha(0.2), unit(hotAdd.Get()))
		}, ui.Snappy).Get), s.TextColor(s.Palette.Accent))
		add.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("plus", 16)
				ui.Text(o.Add).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		add.OnClick(func() {
			if n.Get() < 12 {
				set(n.Get() + 1)
			}
		})
	})
	return root
}
