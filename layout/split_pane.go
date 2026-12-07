package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// SplitPane sets two panes side by side; *size is the first's width in DIPs.
//
// The bones are the kernel's ui.Split: a one-DIP line that warms to the
// accent under the pointer, tabbable, moved by the arrows, remembered past
// the room that cannot show it. SplitLimits, SplitReset and SplitGap are
// chained by the call site, so the face keeps only what a layout cannot:
// the bad-value panic, and the log of a size the host was told to remember.
func SplitPane(c *ui.Context, size *float32, first, second func()) ui.Element {
	return pane(c, "SplitPane", size, first, second, false, false)
}

// pane is the split behind the four faces, told apart by the axis and by
// whether *size is read as DIPs or as a share of the room.
func pane(c *ui.Context, name string, size *float32, first, second func(), vertical, percent bool) ui.Element {
	if size == nil || !finite(*size) || *size < 0 {
		panic("layout: " + name + " needs a finite, non-negative size")
	}
	var root ui.Element
	switch {
	case vertical && percent:
		root = ui.SplitVerticalPercent(c, size, first, second)
	case vertical:
		root = ui.SplitVertical(c, size, first, second)
	case percent:
		root = ui.SplitPercent(c, size, first, second)
	default:
		root = ui.Split(c, size, first, second)
	}
	return logged(root, name, size)
}

// logged keeps the audit trail of a divider that moved. The face plays no cue:
// the kernel's handle is not ours to watch, and a drag commits nothing until
// the pointer lets go, which this build cannot see.
func logged(root ui.Element, name string, size *float32) ui.Element {
	if root.Changed() {
		kit.Log(name, "resized", "size", *size)
	}
	return root
}
