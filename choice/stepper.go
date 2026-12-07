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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Padding(t.Space(0.5)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Label(label).FocusGroup(ui.Horizontal)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	down := ui.Local(root, "down", func() bool { return false })
	set := func(v float64) {
		v = snap(min(hi, max(lo, v)), lo, step)
		if v > hi {
			v -= step
		}
		if v != *value {
			*down = v < *value
			*value = v
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("Stepper", "changed", "value", v)
		}
	}
	button := func(name, glyph string, off bool) ui.Element {
		// TODO(mygo 1.0): .Radius(t.Radius - t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := ui.ButtonBase().Label(fmt.Sprintf(name, label)).Disabled(off).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.Radius(t.Radius - t.Space(0.5)))
		bg := s.Color{}
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if b.Hovered() {
			bg = s.Palette.SurfaceHover
		}
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, quick).Get))
		return kit.Press(b).Children(func() { ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
	}
	return root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("minus")
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if button(o.Decrease, "minus", *value <= lo).Clicked() || root.Shortcut(0, ui.KeyDown) {
			set(*value - step)
		}
		// TODO(mygo 1.0): .MinWidth(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(fmt.Sprintf(o.Format, *value)).ContentTransition(ui.ContentTransition{Numeric: true, Down: *down}).
			Style(s.MinWidth(t.Space(10)), s.TextAlign(s.Center), s.FontWeight(s.Bold))
		c.Key("plus")
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if button(o.Increase, "plus", *value >= hi).Clicked() || root.Shortcut(0, ui.KeyUp) {
			set(*value + step)
		}
	})
}
