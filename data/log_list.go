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
	root := frame(label).Style(s.Height(height(o.Height)))
	list := ui.NewSignal(ui.ListState{FollowEnd: true, FollowAnimation: &ui.Smooth})
	seen := ui.NewSignal[int](0)
	from := seen.Peek()
	seen.Set(len(lines))
	root.Children(func() {
		ui.List(list, len(lines), func(i int) {
			l := lines[i]
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(1), t.Space(3)), s.FontFeatures("tnum"))
			if *ui.NewSignal(i >= from) {
				kit.Arrive(row, s.Transform{}, 0)
			}
			row.Children(func() {
				kit.Muted(l.Time).Style(s.NoShrink(true), s.SingleLine(true))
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
