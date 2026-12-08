package color

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShadePad sets saturation across and value up.
func ShadePad(label string, value *style.Color) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("color: ShadePad needs a label and a color")
	}
	t := ui.Untrack(c.Theme)
	w, h := t.Space(48), t.Space(32)
	root := ui.Box().Style(style.Width(w), style.Height(h), style.NoShrink(true),
		style.Radius(t.Radius), style.Cursor(style.CursorPointer)).Focusable().Role(ui.RoleSlider).Label(label)
	// 色相、饱和度与明度住进信号：指针与方向键都改它，面板与滑块读它画。
	h0, s0, v0 := hsv(*value)
	vals := ui.NewSignal([3]float64{h0, s0, v0})
	bucket := ui.NewSignal([2]int{int(s0 * 10), int(v0 * 10)})
	set := func(ns, nv float64, keyed bool) {
		cur := vals.Peek()
		ns, nv = max(0, min(ns, 1)), max(0, min(nv, 1))
		if ns == cur[1] && nv == cur[2] {
			return
		}
		vals.Set([3]float64{cur[0], ns, nv})
		*value = fromHSV(cur[0], ns, nv, value.A)
		root.SetChanged()
		// 每挪一格才响一声：拖动时逐像素都响太吵。
		if b := [2]int{int(ns * 10), int(nv * 10)}; keyed || b != bucket.Peek() {
			bucket.Set(b)
			sound.Play(sound.Tick)
			kit.Log("ShadePad", "moved", "s", b[0], "v", b[1])
		}
	}
	root.OnShortcut(0, ui.KeyRight, func() { v := vals.Peek(); set(v[1]+0.01, v[2], true) })
	root.OnShortcut(0, ui.KeyLeft, func() { v := vals.Peek(); set(v[1]-0.01, v[2], true) })
	root.OnShortcut(0, ui.KeyUp, func() { v := vals.Peek(); set(v[1], v[2]+0.01, true) })
	root.OnShortcut(0, ui.KeyDown, func() { v := vals.Peek(); set(v[1], v[2]-0.01, true) })
	// 按下与拖动都走 OnPointer：按在面板上就跳过去，拖出边界也还跟着。
	root.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerCancel || ev.Button != 0 {
			return
		}
		set(float64(ev.X/w), float64(1-ev.Y/h), false)
	})
	root.Range(0, 100, func() float64 { return vals.Get()[1] * 100 })
	// Draw 不订阅绑定：把值和握持状态在 Effect 里读成快照，再让面板重画。
	shown, held := vals.Peek(), kit.Pressed(root)
	grip := ui.AnimateTo(func() float32 { return unit(held.Get()) }, ui.Snappy)
	ui.Effect(func() {
		shown = vals.Get()
		root.Repaint()
	})
	ui.Effect(func() {
		grip.Get()
		root.Repaint()
	})
	return kit.Arrive(root, style.Transform{Scale: 0.96}, 0).Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		s, v := shown[1], shown[2]
		full, white, black := fromHSV(shown[0], 1, 1, 255), fromHSV(0, 0, 1, 255), fromHSV(0, 0, 0, 255)
		p.FillGradient(r, ui.LinearGradient{From: white, To: full, Angle: 90}, 0)
		p.FillGradient(r, ui.LinearGradient{From: black.Alpha(0), To: black, Angle: 180}, 0)
		var k ui.Path
		p.StrokePath(k.Circle(r.X+r.W*float32(s), r.Y+r.H*float32(1-v), t.Space(2)*(1+0.2*grip.Peek())), 2, white)
	}))
}
