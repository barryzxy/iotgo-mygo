package color

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlphaSlider sets a color's opacity over a checkered track.
func AlphaSlider(label string, value *style.Color) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("color: AlphaSlider needs a label and a color")
	}
	t := ui.Untrack(c.Theme)
	pad, track := t.Space(3), t.Space(3)
	// 滑块在 1.0 里吃信号：不透明度放进信号，改动写回调用方的颜色。
	a := ui.NewSignal(float64(value.A) / 255)
	step := ui.NewSignal(int(value.A) / 13)
	s := ui.SliderBase(a, 0, 1, ui.SliderOptions{Step: 0.01}).Label(label).
		Style(style.Width(t.Space(64)), style.Height(t.Space(6)), style.Padding(0, pad, 0, pad))
	// 键盘每按一步都要响：SliderBase 自己吃方向键，而 1.0 里后注册的 OnKey 先跑
	// （engine 把新处理函数接在旧的前面），所以这里只先打个标记再放行，
	// OnChange 里据此绕开「每跨一档才响」的拖动收声规则。
	keyed := false
	s.OnKey(func(k ui.KeyEvent) bool {
		switch k.Key {
		case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown, ui.KeyHome, ui.KeyEnd:
			keyed = k.Mods == 0
		}
		return false
	})
	s.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			keyed = false
		}
	})
	s.OnChange(func() {
		value.A = uint8(a.Peek()*255 + 0.5)
		if n := int(value.A) / 13; keyed || n != step.Peek() {
			step.Set(n)
			sound.Play(sound.Tick)
			kit.Log("AlphaSlider", "moved", "step", n)
		}
		keyed = false
	})
	rtl := ui.Untrack(c.Direction) == ui.RightToLeft
	held := kit.Pressed(s)
	shown := ui.AnimateTo(func() float32 { return float32(a.Get()) }, ui.Snappy)
	grip := ui.AnimateTo(func() float32 { return unit(held.Get()) }, ui.Snappy)
	opaque := *value
	opaque.A = 255
	// 绘制不订阅绑定：这两条 Effect 把值的变化换成重画，Draw 里只 Peek。
	ui.Effect(func() { shown.Get(); s.Repaint() })
	ui.Effect(func() { grip.Get(); s.Repaint() })
	return s.Draw(func(p *ui.Painter, r ui.Rect) {
		bar := ui.Rect{X: r.X + pad, Y: r.Y + (r.H-track)/2, W: r.W - 2*pad, H: track}
		from, to := opaque.Alpha(0), opaque
		if rtl {
			from, to = to, from
		}
		p.Clip(bar, track/2, func() {
			checker(p, bar, t)
			p.FillGradient(bar, ui.LinearGradient{From: from, To: to, Angle: 90}, 0)
		})
		x := bar.X + bar.W*shown.Peek()
		if rtl {
			x = bar.X + bar.W*(1-shown.Peek())
		}
		var k ui.Path
		p.FillPath(k.Circle(x, r.Y+r.H/2, (r.H/2-1)*(0.85+0.15*grip.Peek())), style.Palette.Background)
		p.StrokePath(&k, 1, style.Palette.Border)
	})
}
