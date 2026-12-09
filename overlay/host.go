package overlay

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// hostValue mirrors a host pointer the way hostOpen mirrors a flag: the signal
// drives the widgets, and the ui-clock poll brings the host's own writes back.
// The host writes without telling anyone — it clears a draft, extends a
// deadline — and a view that runs once would never hear it otherwise.
func hostValue[T comparable](ptr *T) *ui.Signal[T] {
	if ptr == nil {
		panic("overlay: nil state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ T) { *ptr = v })
	c := ui.Current()
	var tick func()
	tick = func() {
		if sig.Peek() != *ptr {
			sig.Set(*ptr)
		}
		c.After(16*time.Millisecond, tick)
	}
	c.After(0, tick)
	return sig
}

// ptrString mirrors host *string in a signal so bound widgets stay reactive.
func ptrString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("overlay: nil string state")
	}
	return hostValue(ptr)
}

// ptrPoint mirrors host *ui.Point in a signal for draggable panels.
func ptrPoint(ptr *ui.Point) *ui.Signal[ui.Point] {
	if ptr == nil {
		panic("overlay: nil point")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ ui.Point) { *ptr = v })
	return sig
}

// ptrBool mirrors host *bool in a signal so bound widgets stay reactive.
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("overlay: nil bool state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ bool) { *ptr = v })
	return sig
}

// pullHostOpen mirrors *open into openSig on the ui clock; DrawOver misses empty roots.
func pullHostOpen(root ui.Element, open *bool, openSig *ui.Signal[bool]) {
	if open == nil || openSig == nil {
		return
	}
	c := ui.Current()
	var tick func()
	tick = func() {
		if openSig.Peek() != *open {
			openSig.Set(*open)
		}
		c.After(16*time.Millisecond, tick)
	}
	c.After(0, tick)
}

// bindOpen keeps openSig, *open, and root's OnChange aligned.
func bindOpen(root ui.Element, open *bool, openSig *ui.Signal[bool]) {
	// 与 dialog() 同理：root 只是状态锚，撑成 Fill 会在宿主容器里白占一格。
	root.Style(s.Position(s.Absolute), s.Width(0), s.Height(0))
	pullHostOpen(root, open, openSig)
}

// hostOpen mirrors a host flag the host may well flip from its own handler: the
// signal drives the widgets, and the ui-clock poll brings the host's writes
// back. A view runs once now, so without the poll an overlay would never hear
// the app decide to show it.
func hostOpen(root ui.Element, open *bool) *ui.Signal[bool] {
	if open == nil {
		panic("overlay: nil open state")
	}
	openSig := ptrBool(open)
	pullHostOpen(root, open, openSig)
	return openSig
}

// hostInt mirrors a host *int the way hostOpen mirrors a flag: the signal drives
// the widget, and the poll brings the host's own writes back in.
func hostInt(root ui.Element, count *int) *ui.Signal[int] {
	if count == nil {
		panic("overlay: nil count state")
	}
	sig := ui.NewSignal(*count)
	ui.Watch(sig.Get, func(v, _ int) { *count = v })
	c := ui.Current()
	var tick func()
	tick = func() {
		if sig.Peek() != *count {
			sig.Set(*count)
		}
		c.After(16*time.Millisecond, tick)
	}
	c.After(0, tick)
	return sig
}

// hostTime mirrors a host *time.Time the way hostOpen mirrors a flag: the signal
// drives the countdown, and the poll brings the host's own writes back in, so a
// session extended while the panel is up reaches a view that runs once.
func hostTime(root ui.Element, at *time.Time) *ui.Signal[time.Time] {
	if at == nil {
		panic("overlay: nil time state")
	}
	sig := ui.NewSignal(*at)
	ui.Watch(sig.Get, func(v, _ time.Time) { *at = v })
	c := ui.Current()
	var tick func()
	tick = func() {
		if sig.Peek() != *at {
			sig.Set(*at)
		}
		c.After(16*time.Millisecond, tick)
	}
	c.After(0, tick)
	return sig
}

// followHost watches what a view used to re-read every frame: a host
// pointer, a box's size once layout settles. It runs apply when that moves.
// Writing a signal from here is allowed, unlike in a body that runs once.
func followHost[T comparable](get func() T, apply func(v, was T)) {
	c := ui.Current()
	seen := ui.NewSignal(get())
	var tick func()
	tick = func() {
		if v := get(); v != seen.Peek() {
			seen.Set(v)
		}
		c.After(16*time.Millisecond, tick)
	}
	c.After(0, tick)
	ui.Watch(seen.Get, apply)
}

// wireHostChange notifies root when openSig transitions (user or host).
func wireHostChange(root ui.Element, openSig *ui.Signal[bool]) {
	ui.Watch(openSig.Get, func(v, was bool) {
		if v != was {
			root.SetChanged()
		}
	})
}
