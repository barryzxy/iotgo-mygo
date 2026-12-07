package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Level is a log line's severity.
type Level uint8

// The four levels.
const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// LogLine is a leveled, timed message.
type LogLine struct {
	Level      Level
	Time, Text string
}

// LogListOptions tune a LogList.
type LogListOptions struct {
	// Height of the list; zero gives the default.
	Height float32
	// Levels name the four levels, debug first.
	Levels [4]string
}

// LogList follows leveled lines; new ones fade in.
func LogList(label string, lines []LogLine, o LogListOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("data: LogList needs a label")
	}
	for _, l := range lines {
		if l.Level > LevelError {
			panic(fmt.Sprintf("data: LogList %q has an unknown level", label))
		}
	}
	for i, n := range [4]string{"DEBUG", "INFO", "WARN", "ERROR"} {
		def(&o.Levels[i], n)
	}
	t := c.Theme()
	ink := [4]s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Warning, s.Palette.Danger}
	// TODO(mygo 1.0): .Height(height(o.Height)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := frame(label).Style(s.Height(height(o.Height)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	list := ui.Local(root, "list", func() ui.ListState { return ui.ListState{FollowEnd: true, FollowAnimation: &ui.Smooth} })
	seen := ui.Local(root, "seen", func() int { return 0 })
	from := *seen
	*seen = len(lines)
	root.Children(func() {
		ui.List(list, len(lines), func(i int) {
			l := lines[i]
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(1), t.Space(3)), s.FontFeatures("tnum"))
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if *ui.Local(row, "fresh", func() bool { return i >= from }) {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(row, s.Transform{}, 0)
			}
			row.Children(func() {
				kit.Muted(l.Time).Style(s.NoShrink(true), s.SingleLine(true))
				// TODO(mygo 1.0): .TextColor(ink[l.Level]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Levels[l.Level]).Style(s.FontWeight(s.Bold), s.TextColor(ink[l.Level]), s.Width(t.Space(12)), s.NoShrink(true), s.SingleLine(true))
				ui.Text(l.Text).Style(s.Grow(1))
			})
		}).Label(label).Style(s.Grow(1))
	})
	if len(lines) > from && from > 0 {
		kit.Log("LogList", "appended", "count", len(lines)-from)
	}
	return root
}
