package layout

import "github.com/egoist/mygo/ui"

// SplitStackPercent is SplitStack with *share the first pane's share of the
// room, 0 to 100, so a chart and the rows under it keep their ratio,
// as the window changes height.
func SplitStackPercent(c *ui.Context, share *float32, first, second func()) ui.Element {
	return pane(c, "SplitStackPercent", share, first, second, true, true)
}
