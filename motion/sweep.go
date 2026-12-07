package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var sweep = replay(500*time.Millisecond, ui.EaseInOut)

// Sweep marks text on first build and each run change.
func Sweep(run uint64, text string) ui.Element {
	c := ui.Current()
	if text == "" {
		panic("motion: Sweep needs text")
	}
	t := c.Theme()
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.AlignSelf(s.Start))
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	k := root.Keyframes("crychic.sweep", sweep, ui.KeyframeOptions{Run: run})
	return root.Children(func() {
		// TODO(mygo 1.0): .WidthPercent(100 * k) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.WidthPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Warning.Alpha(0.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.JustifySelf(s.Start), s.AlignSelf(s.End), s.Height(s.Percent(45)), s.Width(s.Percent(
			100*k)), s.Radius(t.Space(0.5)), s.Background(s.Palette.
			Warning.Alpha(0.4)))
		ui.Text(text).Style(s.ColumnStart(1), s.RowStart(1))
	})
}
