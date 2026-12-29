package choice

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepperOptions tune a Stepper.
type StepperOptions struct {
	// Format writes the value; "%.0f" when empty.
	Format string
	// Decrease and Increase format the button names; "Decrease %s".
	Decrease, Increase string
}

// Stepper is minus and plus around a rolling value.
func Stepper(label string, value *float64, lo, hi, step float64, o StepperOptions) ui.Element {
	c := ui.Current()
	sliderArgs("Stepper", label, value, lo, hi, step)
	if step == 0 {
		panic("choice: Stepper needs a step")
	}
	if o.Format == "" {
		o.Format = "%.0f"
	}
	if o.Decrease == "" {
		o.Decrease = "Decrease %s"
	}
	if o.Increase == "" {
		o.Increase = "Increase %s"
	}
	t := ui.Untrack(c.Theme)
	state := ptrFloat64(value)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Padding(t.Space(0.5)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Label(label).FocusGroup(ui.Horizontal)
	down := ui.NewSignal(false)
	set := func(v float64) {
		v = snap(min(hi, max(lo, v)), lo, step)
		if v > hi {
			v -= step
		}
		if v != state.Get() {
			down.Set(v < state.Get())
			state.Set(v)
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("Stepper", "changed", "value", v)
		}
	}
	button := func(name, glyph string, off func() bool, fn func()) ui.Element {
		b := ui.ButtonBase().Label(fmt.Sprintf(name, label)).Disabled(off).Style(s.Width(t.Space(7)), s.Height(t.Space(7)), s.Radius(theme.Inner(t.Radius, t.Space(0.5))))
		bHot := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			if bHot.Get() {
				return s.Palette.SurfaceHover
			}
			return s.Color{}
		}, quick).Get))
		kit.Press(b).OnClick(fn).Children(func() { ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
		return b
	}
	return root.Children(func() {
		// 触顶触底要跟着读数变，所以 Disabled 收的是取值函数，不是建件时的一次判断。
		button(o.Decrease, "minus", func() bool { return state.Get() <= lo }, func() { set(state.Get() - step) }).Key("minus")
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, state.Get()) }).ContentTransition(ui.ContentTransition{Numeric: true}).
			Style(s.MinWidth(t.Space(10)), s.TextAlign(s.Center), s.FontWeight(s.Bold), ui.Animate(&ui.Transition{Animation: quick}))
		button(o.Increase, "plus", func() bool { return state.Get() >= hi }, func() { set(state.Get() + step) }).Key("plus")
		root.OnShortcut(0, ui.KeyDown, func() { set(state.Get() - step) })
		root.OnShortcut(0, ui.KeyUp, func() { set(state.Get() + step) })
	})
}
