package agent

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageGenerating is a sheen placeholder with a percent.
func ImageGenerating(prompt string, progress func() float64) ui.Element {
	c := ui.Current()
	p0 := progress()
	if prompt == "" || !(p0 >= 0 && p0 <= 1) {
		panic(fmt.Sprintf("agent: ImageGenerating %q needs a prompt and progress from 0 to 1", prompt))
	}
	t := ui.Untrack(c.Theme)
	// 减少动效是窗口偏好，建件读一次：整块占位图要么闪要么不闪，跟帧无关。
	reduce := ui.Untrack(c.Preferences).ReduceMotion
	gen := extGen(progress)
	root := ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius*2), s.Overflow(s.Clip), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Role(ui.RoleProgress).Range(0, 1, p0)
	return root.Children(func() {
		ui.DynamicOn(gen.Get, func(int) {
			progress := progress()
			shimmer := ui.Loop(400*time.Millisecond, ui.Linear)
			canvas := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(1.5), s.Align(s.Center), s.Justify(s.Center)).Style(s.Opacity(func() float32 {
				return 0.88 + 0.12*shimmer.Get()
			}))
			if progress < 1 && !reduce {
				sheen := ui.Loop(1600*time.Millisecond, ui.Linear)
				canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
					// 画笔不订阅信号：斜光的位置由 Loop 自己的帧循环推着走，这里只取现值。
					ph := float64(sheen.Peek())
					band := r.W / 3
					x := r.X - band + float32(ph)*(r.W+2*band)
					for i, a := range []float32{0.08, 0.14, 0.08} {
						p.Fill(ui.Rect{X: x + float32(i)*band/3, Y: r.Y, W: band / 3, H: r.H}, s.Palette.Text.Alpha(a), 0)
					}
					p.RepaintNext()
				}))
			}
			canvas.Children(func() {
				ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Must("image")).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.TextColor(s.Palette.TextMuted))
					kit.Numeric(fmt.Sprintf("%.0f%%", progress*100)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.3)))
				})
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Background(s.Palette.Background)).Style(s.Padding(t.Space(2), t.Space(3), t.Space(3))).Children(func() {
				kit.Muted(prompt).Style(s.FontSize(t.Rem(0.8)), s.Wrap(true))
				bar("progress", progress, s.Palette.Accent)
			})
		})
	})
}
