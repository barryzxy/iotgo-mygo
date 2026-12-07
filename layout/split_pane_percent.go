package layout

import "github.com/egoist/mygo/ui"

// SplitPanePercent is SplitPane with *share the first pane's share of the
// room, from 0 to 100, so both panes grow and shrink with the split in
// proportion. SplitLimits still bound them, in DIPs.
func SplitPanePercent(c *ui.Context, share *float32, first, second func()) ui.Element {
	return pane(c, "SplitPanePercent", share, first, second, false, true)
}
