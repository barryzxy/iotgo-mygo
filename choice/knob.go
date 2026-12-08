package choice

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KnobOptions tune a Knob.
type KnobOptions struct {
	// Step is one detent; a hundredth of the range.
	Step float64
	// Format writes the value; "%.0f" when empty.
	Format string
}

// Knob is a dial dragged or keyed; its arc fills.
func Knob(label string, value *float64, lo, hi float64, o KnobOptions) ui.Element {
	c := ui.Current()
	sliderArgs("Knob", label, value, lo, hi, o.Step)
	if o.Step == 0 {
		o.Step = (hi - lo) / 100
	}
	if o.Format == "" {
		o.Format = "%.0f"
	}
	t := ui.Untrack(c.Theme)
	size := t.Space(16)
	state := ptrFloat64(value)
	drag := ui.NewSignal(state.Peek())
	root := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorResizeNS)).Focusable().Label(label).Role(ui.RoleSlider)
	set := func(v float64) {
		v = snap(min(hi, max(lo, v)), lo, o.Step)
		if v > hi {
			v -= o.Step
		}
		if v != state.Get() {
			state.Set(v)
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("Knob", "changed", "value", v)
		}
	}
	held := ui.NewSignal(false)
	var lastY float32
	root.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				held.Set(true)
				lastY = ev.Y
			}
		case ui.PointerMove:
			if held.Get() {
				dy := ev.Y - lastY
				lastY = ev.Y
				if dy != 0 {
					v := drag.Get() - float64(dy)/float64(2*size)*(hi-lo)
					drag.Set(min(hi, max(lo, v)))
					set(drag.Get())
				}
			}
		case ui.PointerRelease, ui.PointerCancel:
			held.Set(false)
			drag.Set(state.Get())
		}
	})
	ui.Watch(state.Get, func(v, _ float64) {
		if !held.Get() {
			drag.Set(v)
		}
	})
	up, down := ui.KeyRight, ui.KeyLeft
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		up, down = down, up
	}
	root.OnShortcut(0, up, func() { set(state.Get() + o.Step) })
	root.OnShortcut(0, ui.KeyUp, func() { set(state.Get() + o.Step) })
	root.OnShortcut(0, down, func() { set(state.Get() - o.Step) })
	root.OnShortcut(0, ui.KeyDown, func() { set(state.Get() - o.Step) })
	root.OnShortcut(0, ui.KeyHome, func() { set(lo) })
	root.OnShortcut(0, ui.KeyEnd, func() { set(hi) })
	root.Range(lo, reach(lo, hi, o.Step), state).Step(o.Step)
	frac := ui.AnimateTo(func() float32 { return fraction(state.Get(), lo, hi) }, ui.Snappy)
	// Draw 不跟信号：effect 盯着弧的插值，动一格就重画一格。
	ui.Effect(func() { _ = frac.Get(); root.Repaint() })
	w := t.Space(1.5)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-w
		k := frac.Peek()
		p.Transform(ui.Rotation(135).Around(cx, cy), func() {
			var track, fill ui.Path
			p.StrokePath(track.Circle(cx, cy, rad).Trim(0, 0.75), w, s.Palette.Border)
			if k > 0 {
				p.StrokePath(fill.Circle(cx, cy, rad).Trim(0, 0.75*k), w, s.Palette.Accent)
			}
		})
		a := (135 + 270*float64(k)) * math.Pi / 180
		x, y, d := cx+rad*float32(math.Cos(a)), cy+rad*float32(math.Sin(a)), w*2.4
		p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, s.Palette.AccentText, d/2)
		p.Border(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, s.Palette.Accent, 1, d/2)
	})
	return root.Children(func() {
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, state.Get()) }).PassThrough(true).Style(s.FontWeight(s.Bold))
	})
}
