package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SegmentProgress is n segments filling in order.
func SegmentProgress(label string, n int, done func() int) ui.Element {
	c := ui.Current()
	d0 := done()
	if label == "" || n < 1 || d0 < 0 || d0 > n {
		panic("feedback: SegmentProgress needs a label, n >= 1 and 0 <= done <= n")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Role(ui.RoleProgress).Label(label).Range(0, float64(n), float64(d0))
	return root.Children(func() {
		for i := range n {
			seg := ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(t.Space(1.5)), s.Radius(t.Space(0.75)), s.Background(s.Palette.Border), s.Overflow(s.Clip)).Key(i)
			seg.Children(func() {
				a := ui.Smooth
				a.Delay = time.Duration(i) * 60 * time.Millisecond
				fill := ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Bottom(0), s.Background(s.Palette.Accent))
				w := ui.AnimateTo(func() float32 { return float32(100 * unit(i < done())) }, a)
				fill.Style(s.Width(func() s.Length { return s.Percent(w.Get()) }))
			})
		}
	})
}
