package layout

import (
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Masonry puts each item in the shortest of n columns.
func Masonry(columns int, items []func()) ui.Element {
	c := ui.Current()
	if columns < 1 {
		panic("layout: Masonry needs a column")
	}
	gap := c.Theme().Space(3)
	root := ui.Box().Style(s.Width(s.Fill))
	w := root.LayoutBounds().W
	colW := max(0, (w-gap*float32(columns-1))/float32(columns))
	used, boxes, sum := make([]float32, len(items)), make([]ui.Element, len(items)), make([]float32, columns)
	root.Children(func() {
		for i, item := range items {
			// TODO(mygo 1.0): .Width(colW) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.Box().Key(i).Style(s.Position(s.Absolute), s.Width(colW), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true}))
			used[i] = b.LayoutBounds().H
			j := slices.Index(sum, slices.Min(sum))
			// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
			b.Style(s.Left(float32(j) * (colW + gap))).Style(s.Top(sum[j])).Children(item)
			sum[j] += used[i] + gap
			boxes[i] = b
		}
	})
	if len(items) > 0 {
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Height(slices.Max(sum) - gap))
	}
	kit.Settle(root, append(used, w), func() []float32 {
		h := make([]float32, 0, len(boxes)+1)
		for _, b := range boxes {
			h = append(h, b.LayoutBounds().H)
		}
		return append(h, root.LayoutBounds().W)
	})
	return root
}
