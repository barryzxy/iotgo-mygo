package input

import (
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ptrString mirrors a host *string in a signal so bound widgets stay reactive.
// The component keeps owning the signal: the host pointer is only a view of it,
// which is what 1.0 wants (a widget reads a signal, not a plain address).
func ptrString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("input: nil string state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ string) { *ptr = v })
	return sig
}

// ptrBool mirrors a host *bool in a signal.
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("input: nil bool state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ bool) { *ptr = v })
	return sig
}

// ptrInt mirrors a host *int in a signal.
func ptrInt(ptr *int) *ui.Signal[int] {
	if ptr == nil {
		panic("input: nil int state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ int) { *ptr = v })
	return sig
}

// ptrFloat64 mirrors a host *float64 in a signal.
func ptrFloat64(ptr *float64) *ui.Signal[float64] {
	if ptr == nil {
		panic("input: nil float64 state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ float64) { *ptr = v })
	return sig
}

// finite reports whether v is finite.
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// asciiDigits keeps only ASCII digits.
func asciiDigits(s string) string {
	var out strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			out.WriteRune(r)
		}
	}
	return out.String()
}

// wireChanged marks root changed whenever input reports a change, then runs then.
// 0.11.1 polled input.Changed() from the view, which ran every frame; a 1.0 view
// runs once, so the flag has to ride the change event instead.
//
//	input.OnChange(func() { root.SetChanged(); sound.Play(sound.Tick); then() })
//
// input is a plain element or a typed text widget, which OnChange returns
// differently.
func wireChanged(root ui.Element, input any, then func()) {
	mark := func() {
		root.SetChanged()
		sound.Play(sound.Tick)
		if then != nil {
			then()
		}
	}
	switch e := input.(type) {
	case ui.Element:
		e.OnChange(mark)
	case *ui.TextInputElement:
		e.OnChange(mark)
	case *ui.TextAreaElement:
		e.OnChange(mark)
	default:
		panic("input: wireChanged needs a text input or text area")
	}
}

// numberBase is the row holding a number and its arrows.
func numberBase() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(style.Align(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Background))
}

// wireStepper runs step once per arrow click or arrow key. A 0.11.1 view found a
// click by polling Clicked every frame, which a 1.0 view, run once, cannot:
//
//	wireStepper(root, decrease, increase, func(dir int) { … })
//
// dir is -1 down and 1 up, so a field clamps and reports inside step.
func wireStepper[N int | float64](root ui.Element, decrease, increase ui.Element, step func(dir N)) {
	fire := func(dir N) { step(dir) }
	decrease.OnClick(func() { fire(-1) })
	increase.OnClick(func() { fire(1) })
	root.OnShortcut(0, ui.KeyDown, func() { fire(-1) })
	root.OnShortcut(0, ui.KeyUp, func() { fire(1) })
}

// every repeats tick every d until it reports false or the branch goes.
// c.After arms one timer and hands back its cancel, so a countdown arms the
// next one from within the last:
//
//	every(c, time.Second, func() bool { left.Set(left.Peek() - 1); return left.Peek() > 0 })
//
// Call it while the branch is being made, so its cleanup can cancel the timer.
func every(d time.Duration, tick func() bool) {
	c := ui.Current()
	var cancel func()
	var step func()
	step = func() {
		cancel = c.After(d, func() {
			if tick() {
				step()
			}
		})
	}
	step()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
}
