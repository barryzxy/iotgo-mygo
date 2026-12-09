package desktop

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// hud shows a level in segments; it fades a moment after the level moves.
//
// 视图只装配一次，所以「刚刚改过」不能靠每帧比较上一次的档位：档位是信号，
// 它一改就重新亮起来，一秒半后再淡出。连续拖动时先取消上一次的淡出，免得
// 旧计时器把新的一次提前关掉。
func hud(label string, mark func() string, level func() float32) ui.Element {
	c := ui.Current()
	t := theme()
	root := ui.Column().Style(s.Width(t.Space(48)), s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Align(s.Center), s.Radius(t.Radius*2.5), s.Background(t.
		SurfaceHover.Alpha(0.94)), s.BorderWidth(1), s.BorderColor(t.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: t.
		Text.Alpha(0.12)})).Role(ui.RoleStatus).Label(label)
	// 计时器自己维护的状态：show 在装配期就先亮一下，写上走 OwnedWrite 报备。
	shown := ui.NewSignal(false).OwnedWrite()
	var fade func()
	show := func() {
		if fade != nil {
			fade()
		}
		shown.Set(true)
		fade = c.After(1500*time.Millisecond, func() { shown.Set(false) })
	}
	ui.Watch(level, func(float32, float32) { show() })
	show()
	root.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return unit(shown.Get()) }, ui.Smooth)))
	n := func() int { return int(math.Round(float64(level()) * 16)) }
	return root.Children(func() {
		ui.Dynamic(func() {
			glyph(mark(), 32).Style(s.TextColor(t.Text)).ContentTransition(ui.ContentTransition{})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
			for i := range 16 {
				seg := ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(t.Space(1.5)), s.Radius(999))
				seg.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Text, unit(i < n())) }, ui.Snappy).Get))
			}
		})
	})
}
