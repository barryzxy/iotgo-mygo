package project

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MindMapOptions word the add button.
type MindMapOptions struct{ Add string }

// MindMap shows nodes branching from a center; cue Pop.
func MindMap(center string, branches []string, added *int, o MindMapOptions) ui.Element {
	c := ui.Current()
	if center == "" || added == nil || *added < -1 || *added > len(branches) || len(branches) > 8 {
		panic(fmt.Sprintf("project: MindMap %q needs state and at most 8 branches", center))
	}
	unique("MindMap", branches)
	def(&o.Add, "Add branch")
	t := ui.Untrack(c.Theme)
	nodeH, pad, gap, centerW, centerH := t.Space(9), t.Space(3), t.Space(2), t.Space(26), t.Space(11)
	root := card()
	root.Children(func() {
		canvas := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(80)))
		// 画布与节点都要布局之后才有盒子，装配那一轮读 LayoutBounds 是 0：把当时
		// 的 0 钉进闭包，圆心和半径就都成了 0，支路全挤在中心上。这里改成每帧
		// 现读 Size，圆、半径与节点位置都跟着画布走（缩放窗口也跟着收）。
		area := canvas.Size()
		cx := func() float32 { return area.Get().Width / 2 }
		cy := func() float32 { return area.Get().Height / 2 }
		// Side nodes fit between the center and the edge.
		nodeW := func() float32 { return min(t.Space(24), max(0, cx()-centerW/2-gap-pad)) }
		at := func(k int) (float32, float32) {
			a := -math.Pi/2 + 2*math.Pi*float64(k)/float64(len(branches))
			rx, ry := cx()-nodeW()/2-pad, cy()-nodeH/2-pad
			return cx() + rx*float32(math.Cos(a)), cy() + ry*float32(math.Sin(a))
		}
		// 生长动画在 1.0 是独立的值而不是元素上的通道：每条支路建一条，
		// 错开的 Delay 仍在 KeyframeOptions 里，绘制时各自读 Get。
		grow := make([]*ui.Animated, len(branches))
		for k := range branches {
			grow[k] = ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 400 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
				ui.KeyframeOptions{Delay: time.Duration(k) * 50 * time.Millisecond})
		}
		// 绘制拿到的 r 就是这一帧的盒子，弧线跟着它算，不必等信号。
		canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			hereX, hereY := r.W/2, r.H/2
			sideW := min(t.Space(24), max(0, hereX-centerW/2-gap-pad))
			rx, ry := hereX-sideW/2-pad, hereY-nodeH/2-pad
			for k, branch := range branches {
				a := -math.Pi/2 + 2*math.Pi*float64(k)/float64(len(branches))
				x, y := hereX+rx*float32(math.Cos(a)), hereY+ry*float32(math.Sin(a))
				var path ui.Path
				mx := r.X + hereX + (x-hereX)/2
				path.MoveTo(r.X+hereX, r.Y+hereY).CubeTo(mx, r.Y+hereY, mx, r.Y+y, r.X+x, r.Y+y)
				p.StrokePath(path.Trim(0, grow[k].Get()), 1.5, labelInk(t, branch).Alpha(0.55))
			}
		}))
		canvas.Children(func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(func() float32 { return cx() - centerW/2 }), s.Top(func() float32 { return cy() - centerH/2 }), s.Align(s.Center), s.Justify(s.Center), s.Padding(0, t.Space(3)), s.Radius(999), s.Background(s.Palette.
				Accent), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: kit.Shade(0.12)})).Style(s.Width(centerW), s.Height(centerH)).Label(center).
				Children(func() {
					ui.Text(center).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText), s.MinWidth(0), s.SingleLine(true))
				})
			for k, branch := range branches {
				ink := labelInk(t, branch)
				node := ui.Box().Style(s.Position(s.Absolute), s.Left(func() float32 {
					x, _ := at(k)
					return x - nodeW()/2
				}), s.Top(func() float32 {
					_, y := at(k)
					return y - nodeH/2
				}), s.Align(s.Center), s.Justify(s.Center), s.Padding(0, t.Space(2)), s.Radius(999), s.Background(t.Background.Mix(ink, 0.14)), s.BorderWidth(1), s.BorderColor(ink.Alpha(0.45))).Style(s.Width(nodeW), s.Height(nodeH)).Label(branch).Key(branch)

				kit.Arrive(node, s.Transform{Scale: 0.5}, time.Duration(k)*50*time.Millisecond).Children(func() {
					ui.Text(branch).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(ink), s.MinWidth(0), s.SingleLine(true))
				})
			}
		})
		full := len(branches) == 8
		ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2.5)), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			b := kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(999)).Disabled(full))
			bHot := kit.
				Hover(b)

			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
			b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(bHot.Get())) }, ui.Snappy).Get))
			b.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("plus", 14)
					ui.Text(o.Add).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true))
				})
			})
			b.OnClick(func() {
				if !full {
					*added = len(branches)

					sound.Play(sound.Pop)
					kit.Log("MindMap", "added", "count", len(branches)+1)
				}
			})
		})
	})
	return root
}
