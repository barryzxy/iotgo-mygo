package layout

import (
	"slices"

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
	gap := ui.Untrack(c.Theme).Space(3)
	root := ui.Box().Style(s.Width(s.Fill))
	// What a masonry lays out is what it measured, and a measurement is asked
	// of the engine as the element paints rather than sent by a signal: these
	// few are written from that pass, which is what OwnedWrite is for.
	width := ui.NewSignal(float32(0)).OwnedWrite()
	left := make([]*ui.Signal[float32], len(items))
	top := make([]*ui.Signal[float32], len(items))
	colW := ui.NewSignal(float32(0)).OwnedWrite()
	used := make([]float32, len(items))
	boxes := make([]ui.Element, len(items))
	for i := range items {
		left[i] = ui.NewSignal(float32(0)).OwnedWrite()
		top[i] = ui.NewSignal(float32(0)).OwnedWrite()
	}
	root.Children(func() {
		for i, item := range items {
			b := ui.Box().Key(i).Style(
				s.Position(s.Absolute),
				s.Width(colW.Get),
				s.Left(left[i].Get),
				s.Top(top[i].Get),
			)
			b.Children(item)
			boxes[i] = b
		}
	})
	relayout := func() []float32 {
		w := root.LayoutBounds().W
		width.Set(w)
		cw := max(0, (w-gap*float32(columns-1))/float32(columns))
		colW.Set(cw)
		sum := make([]float32, columns)
		for i, b := range boxes {
			used[i] = float32(int(b.LayoutBounds().H + 0.5))
			j := slices.Index(sum, slices.Min(sum))
			left[i].Set(float32(j) * (cw + gap))
			top[i].Set(sum[j])
			sum[j] += used[i] + gap
		}
		if len(items) > 0 {
			root.Style(s.Height(slices.Max(sum) - gap))
		}
		out := append(slices.Clone(used), w)
		return out
	}
	kit.Settle(root, relayout(), relayout)
	return root
}
