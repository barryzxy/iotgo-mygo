package color

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HueRing sets a hue by dragging round a ring.
func HueRing(label string, hue *float64) ui.Element {
	c := ui.Current()
	if label == "" || hue == nil || !(*hue >= 0 && *hue < 360) {
		panic(fmt.Sprintf("color: HueRing %q needs a hue from 0 to 360", label))
	}
	t := ui.Untrack(c.Theme)
	size, w := t.Space(36), t.Space(4)
	root := ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true),
		style.Cursor(style.CursorPointer)).Focusable().Role(ui.RoleSlider).Label(label)
	// 角度住进信号：指针与方向键都改它，刻度与圆点读它画。
	ang := ui.NewSignal(*hue)
	step := ui.NewSignal(int(*hue / 15))
	set := func(h float64, keyed bool) {
		if h = math.Mod(h+360, 360); h == ang.Peek() {
			return
		}
		ang.Set(h)
		*hue = h
		root.SetChanged()
		// 每跨过 15 度才响一声：转动时逐度都响太吵。
		if s := int(h / 15); keyed || s != step.Peek() {
			step.Set(s)
			sound.Play(sound.Tick)
			kit.Log("HueRing", "turned", "step", s)
		}
	}
	root.OnShortcut(0, ui.KeyRight, func() { set(math.Floor(ang.Peek())+1, true) })
	root.OnShortcut(0, ui.KeyUp, func() { set(math.Floor(ang.Peek())+1, true) })
	root.OnShortcut(0, ui.KeyLeft, func() { set(math.Ceil(ang.Peek())-1, true) })
	root.OnShortcut(0, ui.KeyDown, func() { set(math.Ceil(ang.Peek())-1, true) })
	// 按下与拖动都走 OnPointer：按在环上就转过去，拖出边界也还跟着。
	root.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerCancel || ev.Button != 0 {
			return
		}
		set(math.Atan2(float64(ev.X-size/2), float64(size/2-ev.Y))*180/math.Pi, false)
	})
	root.Range(0, 360, func() float64 { return ang.Get() }).Step(1)
	// Draw 不订阅绑定：把角度与握持状态在 Effect 里读成快照，再让环重画。
	shown, held := ang.Peek(), kit.Pressed(root)
	grow := ui.AnimateTo(func() float32 { return 0.87 + 0.13*unit(held.Get()) }, ui.Snappy)
	ui.Effect(func() {
		shown = ang.Get()
		root.Repaint()
	})
	ui.Effect(func() {
		grow.Get()
		root.Repaint()
	})
	stops := make([]ui.GradientStop, 7)
	for i := range stops {
		stops[i] = ui.GradientStop{Color: fromHSV(float64(i)*60, 1, 1, 255), At: float32(i) / 6}
	}
	return kit.Arrive(root, style.Transform{Scale: 0.9}, 0).Draw(kit.Inside(size/2, func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
		var band ui.Path
		p.StrokePathConicGradient(band.Circle(cx, cy, rad), w, ui.ConicGradient{Stops: stops})
		var core ui.Path
		p.FillPath(core.Circle(cx, cy, rad-w), fromHSV(shown, 1, 1, 255))
		a := shown * math.Pi / 180
		kx, ky := cx+rad*float32(math.Sin(a)), cy-rad*float32(math.Cos(a))
		var k ui.Path
		p.FillPath(k.Circle(kx, ky, (w/2-1)*grow.Peek()), style.Palette.Background)
		p.StrokePath(&k, 2, style.Palette.Text)
	}))
}
