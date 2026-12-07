package shell

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// resizeHandle overlays the sidebar's edge, using MyGo's pointer capture.
// Dragging, arrow keys and a double click all report back through SideResized.
func (f *Frame) resizeHandle(shown float32) {
	c := ui.Current()
	o := f.options
	handle := ui.Box().Key("side-resize").Style(s.Position(s.Absolute), s.Left(shown-3), s.Top(0), s.Bottom(0), s.Width(6), s.Cursor(s.CursorResizeEW)).Focusable().Role(ui.RoleSplitter).Label("Resize sidebar")
	next := shown
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	if dx, _, held := handle.Dragged(); held {
		// TODO(mygo 1.0): .Focus() gives the focus once and returns nothing in 1.0 (called every frame, it kept it): in a view, .AutoFocus(); from a handler, el.Focus()
		handle.Focus()
		next += dx
	}
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	if handle.Shortcut(0, ui.KeyLeft) {
		next -= 10
	}
	if handle.Shortcut(0, ui.KeyRight) {
		next += 10
	}
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	width, _ := c.Size()
	// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
	if handle.DoubleClicked() {
		f.width = float32(o.SideWidth)
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	} else if next != shown {
		f.width = min(clampSide(o, next), max(0, width-3))
		c.Invalidate()
	}
	if o.SideResized != nil && f.width != shown {
		o.SideResized(f.width)
	}
	handle.FocusRing(handle.FocusVisible())
}

// divider marks the sidebar's edge without reserving layout space.
func divider() {
	ui.Box().Key("divider").Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Width(1), s.Background(s.Palette.Border))
}
