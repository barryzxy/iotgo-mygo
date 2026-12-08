package kit

import (
	"github.com/egoist/mygo/ui"
)

// Hover reports whether the pointer is over el, as a signal a view can bind.
//
// Before 1.0 an element answered Hovered() on every frame, so a style could
// read it as a plain bool. Now hover arrives as an event, and a view's
// body runs once: a component that paints with hover keeps it in a signal
// made where the element is made, and reads that signal in a binding.
//
// Call it once, beside the element, not inside a binding: each call registers
// a handler and owns a signal.
func Hover(el ui.Element) *ui.Signal[bool] {
	hot := ui.NewSignal(false)
	el.OnHover(func(in bool) { hot.Set(in) })
	return hot
}

// Pressed is Hover for the press state, for a style that leans in while held.
func Pressed(el ui.Element) *ui.Signal[bool] {
	down := ui.NewSignal(false)
	el.OnPress(func(isDown bool) { down.Set(isDown) })
	return down
}
