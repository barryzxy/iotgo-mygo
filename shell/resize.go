package shell

import (
	"github.com/egoist/mygo/ui"
)

// resizeHandle overlays the sidebar's edge, using MyGo's pointer capture.
// Dragging, arrow keys and a double click all report back through SideResized.
func (f *Frame) resizeHandle(c *ui.Context, shown float32) {
	o := f.options
	handle := ui.Box(c).Key("side-resize").Absolute().Left(shown - 3).Top(0).Bottom(0).Width(6).
		Cursor(ui.CursorResizeEW).Focusable().Role(ui.RoleSplitter).Label("Resize sidebar")
	next := shown
	if dx, _, held := handle.Dragged(); held {
		handle.Focus()
		next += dx
	}
	if handle.Shortcut(0, ui.KeyLeft) {
		next -= 10
	}
	if handle.Shortcut(0, ui.KeyRight) {
		next += 10
	}
	width, _ := c.Size()
	if handle.DoubleClicked() {
		f.width = float32(o.SideWidth)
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
func divider(c *ui.Context) {
	ui.Box(c).Key("divider").Absolute().Left(0).Top(0).Bottom(0).Width(1).Background(c.Theme().Border)
}
