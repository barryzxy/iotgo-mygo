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
func SplitPane(size *float32, first, second func()) *ui.SplitElement {
	return pane("SplitPane", size, first, second, false, false)
}

// pane is the split behind the four faces, told apart by the axis and by
// whether *size is read as DIPs or as a share of the room.
func pane(name string, size *float32, first, second func(), vertical, percent bool) *ui.SplitElement {
	if size == nil || !finite(*size) || *size < 0 {
		panic("layout: " + name + " needs a finite, non-negative size")
	}
	sig := ui.NewSignal(*size)
	ui.Watch(sig.Get, func(v, _ float32) { *size = v })
	var root *ui.SplitElement
	switch {
	case vertical && percent:
		root = ui.SplitVerticalPercent(sig, first, second)
	case vertical:
		root = ui.SplitVertical(sig, first, second)
	case percent:
		root = ui.SplitPercent(sig, first, second)
	default:
		root = ui.Split(sig, first, second)
	}
	logged(root, name, size)
	return root
}

// logged keeps the audit trail of a divider that moved. The face plays no cue:
// the kernel's handle is not ours to watch, and a drag commits nothing until
// the pointer lets go, which this build cannot see.
func logged(root *ui.SplitElement, name string, size *float32) {
	root.OnChange(func() {
		kit.Log(name, "resized", "size", *size)
	})
}
