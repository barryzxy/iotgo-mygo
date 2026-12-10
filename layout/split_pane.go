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
	logged(root, name, size, sig)
	return root
}

// logged keeps the audit trail of a divider that moved, and settles the write
// back into *size before any later OnChange runs. The kernel sets the signal
// and fires the first OnChange in the same input handler, while a Watch on the
// signal only speaks at the flush afterwards - so a host that chained its own
// OnChange here (TriPane's OnChange, the app's width setting) would otherwise
// read *size one drag step behind. The first rule of OnChange is that both run
// with the earlier-registered one first, and this is that earlier one.
func logged(root *ui.SplitElement, name string, size *float32, sig *ui.Signal[float32]) {
	root.OnChange(func() {
		*size = sig.Peek()
		kit.Log(name, "resized", "size", *size)
	})
}
