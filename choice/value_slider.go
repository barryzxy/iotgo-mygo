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
	t := ui.Untrack(c.Theme)
	state := ptrFloat64(value)
	s := ui.SliderBase(state, lo, reach(lo, hi, o.Step), ui.SliderOptions{Step: o.Step}).Label(label)
	hot := wireHover(s)
	pressed := wirePointerHeld(s)
	focused := ui.NewSignal(false)
	s.OnFocus(focused.Set)
	show := func() bool { return hot.Get() || pressed.Get() || focused.Get() }
	text := func() string { return fmt.Sprintf(o.Format, state.Get()) }
	rail(s, func() float32 { return fraction(state.Get(), lo, hi) }, false, func(ui.Element) {
		// 气泡的宽度得按内容算：它挂在旋钮上，而旋钮只有 Space(5) 宽，
		// 跟着父的宽度收缩就会被自己的左右内衬把数字挤成零，屏幕上只剩一块黑。
		bubble := ui.Text(text).PassThrough(true).Style(style.SingleLine(true), style.Width(style.MaxContent), style.Attach(style.AnchorTop, style.AnchorBottom), style.Top(-t.Space(1.5)), style.Padding(t.Space(0.5), t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.Text), style.TextColor(style.Palette.Background), style.FontSize(t.Rem(0.85)))
		k := ui.AnimateTo(func() float32 { return unit(show()) }, ui.Snappy)
		bubble.Style(style.ScaleX(func() float32 { return max(k.Get(), 0) }), style.ScaleY(func() float32 { return max(k.Get(), 0) }), ui.LiveOpacity(func() float32 { return min(max(k.Get(), 0), 1) }))
	})
	released(s, state, "ValueSlider")
	return s
}
