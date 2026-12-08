package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HealthBarOptions word the bar; Count takes hp and max.
type HealthBarOptions struct{ Label, Count string }

// HealthBar shows hit points; damage leaves a trail that drains.
func HealthBar(hp *int, most int, o HealthBarOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "HP")
	if hp == nil {
		panic("game: HealthBar needs hp")
	}
	if most <= 0 || *hp < 0 || *hp > most {
		panic(fmt.Sprintf("game: HealthBar %q needs 0 <= hp <= max and a positive max", o.Label))
	}
	def(&o.Count, "%d / %d")
	t := ui.Untrack(c.Theme)
	// 血量归宿主：信号跟着指针走，条宽、颜色和数量都从信号上取。
	cur := hostLive(func() int { return *hp })
	// live 供动画与 Watch 绑定（Get 会订阅）；share 是不订阅的同一份读法，
	// 只给视图体与画布用——在视图体里 Get 会让整块跟着血量重建。
	live := func() float32 { return float32(float64(cur.Get()) / float64(most)) }
	share := func() float32 { return float32(float64(cur.Peek()) / float64(most)) }
	inkOf := func(share float32) style.Color {
		switch {
		case share <= 0.25:
			return style.Palette.Danger
		case share <= 0.5:
			return style.Palette.Warning
		}
		return style.Palette.Success
	}
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5))).Role(ui.RoleMeter).Label(o.Label)
	fill := ui.AnimateTo(live, ui.Snappy)
	lag := ui.NewAnimated(share(), ui.Smooth)
	low := ui.NewSignal(share() <= 0.25 && cur.Peek() > 0)
	// 掉血时残影停在原处，450 毫秒后再往新血量排：只在数变了的时候动。
	ui.Watch(live, func(v, was float32) {
		if v < was {
			lag.Jump(was)
			c.After(450*time.Millisecond, func() { lag.Set(share()) })
		}
		low.Set(v <= 0.25 && cur.Peek() > 0)
	})
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			// 心跳只在低血时有：阈值一跨过就换一颗心，不让循环在满血时空转。
			ui.DynamicOn(low.Get, func(bool) {
				g := glyph("heart", 14)
				g.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return inkOf(live()) }, ui.Snappy).Get))
				if low.Peek() {
					beat := ui.Loop(900*time.Millisecond, ui.EaseInOut)
					g.Style(style.ScaleX(func() float32 { return 1 + 0.15*beat.Get() }), style.ScaleY(func() float32 { return 1 + 0.15*beat.Get() }))
				}
			})
			ui.Text(o.Label).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
			ui.DynamicOn(cur.Get, func(int) {
				kit.Numeric(fmt.Sprintf(o.Count, cur.Peek(), most)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(3.5)), style.Radius(999), style.Background(style.Palette.SurfaceHover))
		// The bar paints from the two values, so it repaints as they move.
		ui.Effect(func() { fill.Get(); lag.Get(); bar.Repaint() })
		bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
			if lag.Peek() > fill.Peek() {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * lag.Peek(), H: r.H}, style.Palette.Danger.Alpha(0.35), 999)
			}
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill.Peek(), H: r.H}, inkOf(share()), 999)
			p.Fill(ui.Rect{X: r.X + r.H/2, Y: r.Y + r.H*0.18, W: max(0, r.W*fill.Peek()-r.H), H: r.H * 0.22}, style.Palette.Background.Alpha(0.3), 999)
		}))
	})
	return root
}
