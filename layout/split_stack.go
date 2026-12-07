package layout

import "github.com/egoist/mygo/ui"

// SplitStack holds two panes stacked; *size is the first's height in DIPs.
//
// The kernel's ui.SplitVertical draws the line and answers the arrows. What
// is this face's is the bad-value panic and the log of a size that moved.
func SplitStack(c *ui.Context, size *float32, first, second func()) ui.Element {
	return pane(c, "SplitStack", size, first, second, true, false)
}
