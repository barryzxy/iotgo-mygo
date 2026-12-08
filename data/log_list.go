package data

import (
	"fmt"
	"slices"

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
func LogList(label string, lines *[]LogLine, o LogListOptions) ui.Element {
	c := ui.Current()
	if label == "" || lines == nil {
		panic("data: LogList needs a label and lines")
	}
	for _, l := range *lines {
		if l.Level > LevelError {
			panic(fmt.Sprintf("data: LogList %q has an unknown level", label))
		}
	}
	for i, n := range [4]string{"DEBUG", "INFO", "WARN", "ERROR"} {
		def(&o.Levels[i], n)
	}
	t := ui.Untrack(c.Theme)
	ink := [4]s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Warning, s.Palette.Danger}
	// The lines are the app's, carried across as they grow: a 1.0
	// list takes its items from a signal, so the feed has to watch
	// the slice it was given.
	rows := track(lines)
	at := ui.NewMemoFunc(func() []int { return index(len(rows.Get())) }, slices.Equal)
	root := frame(label).Style(s.Height(height(o.Height)))
	root.Children(func() {
		// The list follows the tail rather than sitting where it was: an
		// appending log should show the newest line, which is the promise
		// FollowEnd keeps. A row fades in as it mounts, so lines appended
		// after the first batch arrive the same way.
		ui.List(at, func(i int) int { return i }, func(i int, _ ui.ListRow) {
			l := rows.Peek()[i]
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(1), t.Space(3)), s.FontFeatures("tnum"))
			kit.Arrive(row, s.Transform{}, 0).Children(func() {
				kit.Muted(l.Time).Style(s.NoShrink(true), s.SingleLine(true))
				ui.Text(o.Levels[l.Level]).Style(s.FontWeight(s.Bold), s.TextColor(ink[l.Level]), s.Width(t.Space(12)), s.NoShrink(true), s.SingleLine(true))
				ui.Text(l.Text).Style(s.Grow(1))
			})
		}).Label(label).Style(s.Grow(1)).FollowEnd().FollowAnimation(ui.Smooth)
	})
	return root
}
