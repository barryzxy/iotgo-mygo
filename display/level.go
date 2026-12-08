package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LevelOptions tune a Level.
type LevelOptions struct {
	// Label precedes the level number.
	Label string
}

// Level pairs a level number with a progress bar.
func Level(level int, progress func() float64, o LevelOptions) ui.Element {
	c := ui.Current()
	if o.Label == "" {
		o.Label = "Level"
	}
	p := progress()
	if level < 0 || !finite(p) || p < 0 || p > 1 {
		panic("display: Level needs a nonnegative level and progress")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Textf("%s %d", o.Label, level).Style(s.FontWeight(s.Bold))
		ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(2)), s.Radius(999), s.Background(s.Palette.Surface), s.Overflow(s.Clip)).Children(func() {
			fill := ui.Box().Style(s.Height(t.Space(2)), s.Basis(0), s.Radius(999), s.Background(s.Palette.Accent))
			shown := ui.AnimateTo(func() float32 { return float32(progress()) }, ui.Snappy)
			fill.Style(s.Grow(func() float32 { return shown.Get() }))
			ui.Box().Style(s.Basis(0), s.Grow(func() float32 { return 1 - shown.Get() }))
		})
	})
}
