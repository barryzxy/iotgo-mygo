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
	t := c.Theme()
	pad, track := t.Space(3), t.Space(3)
	a := float64(value.A) / 255
	// TODO(mygo 1.0): ui.SliderBase takes a signal in 1.0, not a pointer: keep a in a *ui.Signal and pass it
	// TODO(mygo 1.0): .Width(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .PaddingX(pad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingX(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	s := ui.SliderBase(&a, 0, 1, ui.SliderOptions{Step: 0.01}).Label(label).Style(style.Width(t.Space(64)), style.Height(t.Space(6)), style.Padding(0, pad, 0, pad))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	step := ui.Local(s, "step", func() int { return int(value.A) / 13 })
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	_, _, held := s.Dragged()
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	s.OnChange(func() {
		value.A = uint8(a*255 + 0.5)
		if n := int(value.A) / 13; !held || n != *step {
			*step = n
			sound.Play(sound.Tick)
			kit.Log("AlphaSlider", "moved", "step", n)
		}
	})
	rtl := c.Direction() == ui.RightToLeft
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	shown := s.AnimateTo("a", float32(a), ui.Snappy)
	opaque := *value
	opaque.A = 255
	grip := s.AnimateTo("grip", unit(held), ui.Snappy)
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
		x := bar.X + bar.W*shown
		if rtl {
			x = bar.X + bar.W*(1-shown)
		}
		var k ui.Path
		p.FillPath(k.Circle(x, r.Y+r.H/2, (r.H/2-1)*(0.85+0.15*grip)), style.Palette.Background)
		p.StrokePath(&k, 1, style.Palette.Border)
	})
}
