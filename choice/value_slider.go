package choice

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ValueSliderOptions tune a ValueSlider.
type ValueSliderOptions struct {
	// Step snaps the value; free when zero.
	Step float64
	// Format writes the bubble's value; "%.0f" when empty.
	Format string
}

// ValueSlider is a slider whose value bubble follows the knob.
func ValueSlider(label string, value *float64, lo, hi float64, o ValueSliderOptions) ui.Element {
	c := ui.Current()
	sliderArgs("ValueSlider", label, value, lo, hi, o.Step)
	if o.Format == "" {
		o.Format = "%.0f"
	}
	t := c.Theme()
	s := ui.SliderBase(value, lo, reach(lo, hi, o.Step), ui.SliderOptions{Step: o.Step}).Label(label)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	show := s.Hovered() || s.Pressed() || s.Focused()
	text := fmt.Sprintf(o.Format, *value)
	rail(s, fraction(*value, lo, hi), false, func(ui.Element) {
		// TODO(mygo 1.0): .Top(-t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		bubble := ui.Text(text).Style(style.SingleLine(true), style.Attach(style.AnchorTop, style.AnchorBottom), style.Top(-t.Space(1.5)), style.Padding(t.Space(0.5), t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.
			Text), style.TextColor(style.Palette.
			Background), style.FontSize(t.Rem(0.85)))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		k := bubble.AnimateTo("shown", unit(show), ui.Snappy)
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		bubble.Style(style.ScaleX(max(k, 0)), style.ScaleY(max(k, 0))).Style(ui.LiveOpacity(min(max(k, 0), 1)))
	})
	released(s, "ValueSlider", *value)
	return s
}
