package choice

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var drawIn = ui.Animation{Duration: 160 * time.Millisecond}

// ptrValue mirrors host *T in a signal, both ways.
//
// A 1.0 view is assembled once, so the face follows the signal;
// ui.Watch writes the signal back into the caller's pointer,
// and a per-tick poll carries what the host changed elsewhere.
// The guard keeps our own write-back from topping up the signal.
//
// This bridge cannot be kit.MirrorPtr: the poll must note which
// signal it moved, so fromHost can tell a hand from a host write.
func ptrValue[T comparable](ptr *T) *ui.Signal[T] {
	if ptr == nil {
		panic("choice: nil state")
	}
	sig := ui.NewSignal(*ptr)
	last, alive := *ptr, true
	ui.OnCleanup(func() {
		alive = false
		delete(hostMoves, sig)
	})
	ui.Watch(sig.Get, func(v, _ T) { *ptr, last = v, v })
	kit.EveryTick(func() {
		if !alive {
			return
		}
		if v := *ptr; v != last && v != sig.Peek() {
			hostMoves[sig] = true
			sig.Set(v)
		}
	})
	return sig
}

// hostMoves notes the signals whose last move came from the mirror's poll
// rather than from a hand on the widget. A cue written for the user's own
// change reads it through fromHost and stays quiet for the host's.
var hostMoves = map[any]bool{}

// fromHost reports a host-borne move and consumes the note, so the next
// change counts as whoever made it.
func fromHost(sig any) bool {
	if !hostMoves[sig] {
		return false
	}
	delete(hostMoves, sig)
	return true
}

// ptrBool mirrors host *bool in a signal, as ptrValue does for any type.
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrValue(ptr) }

// ptrInt mirrors host *int in a signal, as ptrValue does for any type.
func ptrInt(ptr *int) *ui.Signal[int] { return ptrValue(ptr) }

// ptrString mirrors host *string in a signal, as ptrValue does for any type.
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr) }

// ptrFloat64 mirrors host *float64, as ptrValue does for any type.
func ptrFloat64(ptr *float64) *ui.Signal[float64] { return ptrValue(ptr) }

// wirePointerHeld follows whether the primary button is down on e.
func wirePointerHeld(e ui.Element) *ui.Signal[bool] {
	held := ui.NewSignal(false)
	e.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				held.Set(true)
			}
		case ui.PointerRelease, ui.PointerCancel:
			if ev.Button == 0 {
				held.Set(false)
			}
		}
	})
	return held
}

// wireSliderRelease ticks and logs after a drag or key change settles.
//
// 两条 watch 都拿 kit.WhenMoved 而不是 ui.Watch：Watch 的第一次 apply 把 prev 给成
// 零值，于是滑条一装配好就被当成「从 0 跳到自己的读数」，人手还没碰它就响一声。宿主
// 整页重装配（一次点击、一次 redraw，连着端口时每半秒一轮）会把这条 watch 再登记一
// 次，响声也就跟着每轮一次——这里记的两声就是它。
func wireSliderRelease(s ui.Element, state *ui.Signal[float64], component string) {
	held := wirePointerHeld(s)
	// 手上按着时不动声，攒到松手再响那一声，拖动一格一响太吵。
	touched := false
	kit.WhenMoved(state.Get, func(_ float64, _ float64) {
		if held.Peek() {
			touched = true
			return
		}
		// A host write is not a hand on the rail: no cue for it.
		if fromHost(state) {
			return
		}
		sound.Play(sound.Tick)
		kit.Log(component, "changed", "value", state.Get())
	})
	kit.WhenMoved(held.Get, func(h, was bool) {
		if !was || h || !touched {
			return
		}
		touched = false
		sound.Play(sound.Tick)
		kit.Log(component, "changed", "value", state.Get())
	})
}

// wireHover tracks pointer hover for animated styles.
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

// unit converts on to an animation target.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// box is a check box whose mark strokes in.
//
// A nil mixed is a box that never shows a dash.
func box(on, mixed func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	idleEdge := t.Border.Mix(t.Text, 0.25)
	b := ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(4))).Style(style.Radius(t.Space(1)), style.NoShrink(true))
	any := func() bool { return mixed != nil && mixed() }
	b.Style(style.Dynamic(func() style.Attr {
		fill, edge := style.Palette.Background, idleEdge
		if on() || any() {
			fill, edge = style.Palette.Accent, style.Palette.Accent
		}
		return style.Of(style.Background(fill), style.BorderWidth(1), style.BorderColor(edge))
	}), style.Hover(style.BorderColor(style.Palette.Accent)), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
	drawn := ui.AnimateTo(func() float32 { return unit(on() || any()) }, drawIn)
	// 只有真会混的盒子才值得为那道横线建动画：常量动画再也跑不到第二次。
	var dash *ui.Animated
	if mixed != nil {
		dash = ui.AnimateTo(func() float32 { return unit(mixed()) }, ui.Snappy)
	}
	// Draw 不跟信号：effect 盯着动画值，动一格就重画一格。
	ui.Effect(func() {
		_ = drawn.Get()
		if dash != nil {
			_ = dash.Get()
		}
		b.Repaint()
	})
	return b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		morph := float32(0)
		if dash != nil {
			morph = dash.Peek()
		}
		mark(p, r, drawn.Peek(), morph, t.Space(0.5), style.Palette.AccentText)
	})
}

// mark strokes a check, part drawn, morphed toward a dash.
func mark(p *ui.Painter, r ui.Rect, drawn, dash, width float32, col style.Color) {
	if drawn <= 0 {
		return
	}
	check := [3][2]float32{{0.22, 0.52}, {0.42, 0.71}, {0.78, 0.31}}
	flat := [3][2]float32{{0.25, 0.5}, {0.5, 0.5}, {0.75, 0.5}}
	var pts [3][2]float32
	for i := range pts {
		pts[i] = [2]float32{
			r.X + r.W*(check[i][0]+(flat[i][0]-check[i][0])*dash),
			r.Y + r.H*(check[i][1]+(flat[i][1]-check[i][1])*dash),
		}
	}
	a, b := span(pts[0], pts[1]), span(pts[1], pts[2])
	left := (a + b) * min(drawn, 1)
	line := [][2]float32{pts[0]}
	if left <= a {
		line = append(line, along(pts[0], pts[1], left/a))
	} else {
		line = append(line, pts[1], along(pts[1], pts[2], (left-a)/b))
	}
	p.StrokePolyline(line, width, col)
}

func span(a, b [2]float32) float32 {
	return float32(math.Hypot(float64(b[0]-a[0]), float64(b[1]-a[1])))
}

func along(a, b [2]float32, f float32) [2]float32 {
	return [2]float32{a[0] + (b[0]-a[0])*f, a[1] + (b[1]-a[1])*f}
}

// dot is a radio circle whose center springs in.
func dot(on func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	idleEdge := t.Border.Mix(t.Text, 0.25)
	d := ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(4))).Style(style.Radius(t.Space(2)), style.NoShrink(true))
	d.Style(style.Dynamic(func() style.Attr {
		fill, edge := style.Palette.Background, idleEdge
		if on() {
			fill, edge = style.Palette.Accent, style.Palette.Accent
		}
		return style.Of(style.Background(fill), style.BorderWidth(1), style.BorderColor(edge))
	}), style.Hover(style.BorderColor(style.Palette.Accent)), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
	k := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
	// Draw 不跟信号：effect 盯着弹跳值，动一格就重画一格。
	ui.Effect(func() { _ = k.Get(); d.Repaint() })
	return d.DrawOver(func(p *ui.Painter, r ui.Rect) {
		s := t.Space(1.5) * max(k.Peek(), 0)
		p.Fill(ui.Rect{X: r.X + (r.W-s)/2, Y: r.Y + (r.H-s)/2, W: s, H: s}, style.Palette.AccentText, s/2)
	})
}

// track is a switch track whose knob springs across.
func track(on func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	w, h, in := t.Space(9), t.Space(5), t.Space(0.5)
	off := t.Border.Mix(t.Text, 0.15)
	tr := ui.Box().Style(style.Width(w), style.Height(h)).Style(style.Radius(h/2), style.NoShrink(true))
	tr.Style(style.Background(func() style.Color { return off.Mix(t.Accent, unit(on())) }), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
	x := ui.AnimateTo(func() float32 { return (w - h) * unit(on()) }, ui.Snappy)
	return tr.Children(func() {
		ui.Box().Style(
			style.Position(style.Absolute), style.Top(in), style.Left(in),
			style.Radius(h), style.Background(style.Palette.AccentText),
			style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.25)}),
			style.Width(h-2*in), style.Height(h-2*in),
			style.X(func() float32 { return x.Get() }),
			ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}),
		)
	})
}

// who names a component and its caller's label.
func who(component, label string) string { return fmt.Sprintf("%s %q", component, label) }

// distinct panics unless items are non-empty and unique.
func distinct(component string, items []string) {
	distinctValues(component, items, func(item string) string { return item })
}

// distinctValues panics unless text keeps them unique and non-empty.
func distinctValues[T comparable](component string, items []T, text func(T) string) {
	if len(items) == 0 {
		panic("choice: " + component + " needs items")
	}
	seen := make(map[T]bool, len(items))
	for _, item := range items {
		if text(item) == "" || seen[item] {
			panic("choice: " + component + " needs distinct, non-empty items")
		}
		seen[item] = true
	}
}

// subset panics unless selected holds distinct items.
func subset(component string, items []string, selected *[]string) {
	if selected == nil {
		panic("choice: " + component + " needs a selection")
	}
	for i, s := range *selected {
		if !slices.Contains(items, s) || slices.Contains((*selected)[:i], s) {
			panic("choice: " + component + " selection holds an unknown or repeated item")
		}
	}
}

// flip adds item when absent and removes it when present.
func flip(items []string, item string) []string {
	if i := slices.Index(items, item); i >= 0 {
		return slices.Delete(slices.Clone(items), i, i+1)
	}
	return append(slices.Clone(items), item)
}
