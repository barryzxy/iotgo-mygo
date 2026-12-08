package media

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ZoomImageOptions tune a ZoomImage.
type ZoomImageOptions struct {
	// Max zoom; zero gives 4.
	Max float64
	// Height of the view; zero gives the default.
	Height  float32
	In, Out string
}

// ZoomImage zooms in quarter steps; drags pan.
func ZoomImage(label string, image *ui.Bitmap, zoom *float64, o ZoomImageOptions) ui.Element {
	c := ui.Current()
	pictures("ZoomImage", label, []*ui.Bitmap{image})
	if o.Max == 0 {
		o.Max = 4
	}
	if !(o.Max > 1) || math.IsInf(o.Max, 0) || zoom == nil || !(*zoom >= 1 && *zoom <= o.Max) {
		panic(fmt.Sprintf("media: ZoomImage %q needs a finite max above 1 and a zoom from 1 to max", label))
	}
	t := ui.Untrack(c.Theme)
	size("ZoomImage", label, &o.Height, t.Space(64))
	def(&o.In, "Zoom in")
	def(&o.Out, "Zoom out")
	const step = 0.25
	view := ui.Box().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Focusable().Label(label)
	// 缩放与平移各住进信号：缩放写回宿主的指针，平移只归这个组件。
	z := host(zoom)
	pan := ui.NewSignal([2]float32{})
	inBox := func() (float32, float32) {
		r := view.LayoutBounds()
		return r.W, r.H
	}
	clamp := func() {
		w, h := inBox()
		lx, ly := float32(z.Peek()-1)*w/2, float32(z.Peek()-1)*h/2
		p := pan.Peek()
		pan.Set([2]float32{max(-lx, min(lx, p[0])), max(-ly, min(ly, p[1]))})
	}
	set := func(v float64) {
		v = max(1, min(o.Max, v))
		if v == z.Peek() {
			return
		}
		z.Set(v)
		clamp()
		view.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("ZoomImage", "zoomed", "zoom", v)
	}
	nudge := func(dx, dy float32) {
		if z.Peek() > 1 {
			p := pan.Peek()
			pan.Set([2]float32{p[0] + dx, p[1] + dy})
			clamp()
			sound.Play(sound.Tick)
		}
	}
	// 滚轮折成刻度：留一格余量，凑满一个 notch 才缩一级，手感与旧的每帧折算一样。
	notch := t.Space(10)
	acc := ui.NewSignal[float32](0)
	view.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.DY < 0 && z.Peek() >= o.Max || ev.DY > 0 && z.Peek() <= 1 {
			return false
		}
		acc.Set(acc.Peek() + ev.DY)
		for acc.Peek() <= -notch {
			acc.Set(acc.Peek() + notch)
			set(z.Peek() + step)
		}
		for acc.Peek() >= notch {
			acc.Set(acc.Peek() - notch)
			set(z.Peek() - step)
		}
		return true
	})
	keys := t.Space(6)
	view.OnShortcut(0, ui.KeyEqual, func() { set(z.Peek() + step) })
	view.OnShortcut(ui.Shift, ui.KeyEqual, func() { set(z.Peek() + step) })
	view.OnShortcut(0, ui.KeyMinus, func() { set(z.Peek() - step) })
	view.OnShortcut(0, ui.Key0, func() { set(1) })
	view.OnShortcut(0, ui.KeyLeft, func() { nudge(keys, 0) })
	view.OnShortcut(0, ui.KeyRight, func() { nudge(-keys, 0) })
	view.OnShortcut(0, ui.KeyUp, func() { nudge(0, keys) })
	view.OnShortcut(0, ui.KeyDown, func() { nudge(0, -keys) })
	// 拖拽平移：按下记起点，移动只把它挪动的差分加到平移上，松手补一声提示。
	var down ui.Point
	moved := false
	view.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			down, moved = ui.Point{X: ev.X, Y: ev.Y}, false
		case ui.PointerMove:
			dx, dy := ev.X-down.X, ev.Y-down.Y
			if z.Peek() <= 1 || dx == 0 && dy == 0 {
				return
			}
			down = ui.Point{X: ev.X, Y: ev.Y}
			p := pan.Peek()
			pan.Set([2]float32{p[0] + dx, p[1] + dy})
			clamp()
			moved = true
		case ui.PointerRelease, ui.PointerCancel:
			if moved {
				moved = false
				sound.Play(sound.Tick)
				kit.Log("ZoomImage", "panned")
			}
		}
	})
	zv := ui.AnimateTo(func() float32 { return float32(z.Get()) }, ui.Snappy)
	px := ui.AnimateTo(func() float32 { return pan.Get()[0] }, ui.Snappy)
	py := ui.AnimateTo(func() float32 { return pan.Get()[1] }, ui.Snappy)
	return view.Children(func() {
		// 缩放与平移都走绑定：Animated 的值是信号，绑定跟着它逐帧重算，
		// 直接写 zv.Get() 会把建件那一刻的数钉死在这件上。
		ui.Image(image).Style(s.Width(s.Fill), s.Height(s.Fill),
			s.X(func() float32 { return px.Get() }), s.Y(func() float32 { return py.Get() }),
			s.ScaleX(func() float32 { return zv.Get() }), s.ScaleY(func() float32 { return zv.Get() }))
		ui.Row().Style(s.Position(s.Absolute), s.InsetEnd(t.Space(2)), s.Bottom(t.Space(2)), s.Gap(t.Space(1))).Children(func() {
			for _, k := range []struct {
				name, glyph string
				by          float64
			}{{o.Out, "zoom-out", -step}, {o.In, "zoom-in", step}} {
				k := k
				a := round(k.name, k.glyph, t.Space(8))
				aHot := kit.Hover(a)
				a.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.Background.Alpha(0.75 + 0.25*unit(aHot.Get()))
				}, ui.Snappy).Get))
				a.OnClick(func() {
					set(z.Peek() + k.by)
				}).Key(k.glyph)
			}
		})
	})
}
