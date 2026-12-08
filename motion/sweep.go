package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var sweep = replay(500*time.Millisecond, ui.EaseInOut)

// Sweep marks text on first build and each run change.
func Sweep(run *ui.Signal[uint64], text string) ui.Element {
	c := ui.Current()
	if text == "" {
		panic("motion: Sweep needs text")
	}
	t := ui.Untrack(c.Theme)
	k := runFrames(run, sweep)
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.AlignSelf(s.Start))
	return root.Children(func() {
		ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.JustifySelf(s.Start), s.AlignSelf(s.End), s.Height(s.Percent(45)), s.Width(func() s.Length { return s.Percent(100 * k.Get()) }), s.Radius(t.Space(0.5)), s.Background(s.Palette.Warning.Alpha(0.4)))
		ui.Text(text).Style(s.ColumnStart(1), s.RowStart(1))
	})
}
