package media

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Line is a lyric shown from At.
type Line struct {
	At   time.Duration
	Text string
}

// LyricsOptions tune a Lyrics.
type LyricsOptions struct {
	// Height of the view; zero gives the default.
	Height float32
}

// Lyrics lights the line at pos and scrolls to it.
func Lyrics(label string, lines []Line, pos time.Duration, o LyricsOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(lines) == 0 {
		panic(fmt.Sprintf("media: Lyrics %q needs a label and lines", label))
	}
	for i, l := range lines {
		if l.Text == "" || l.At < 0 || i > 0 && l.At < lines[i-1].At {
			panic(fmt.Sprintf("media: Lyrics %q lines need text and rising times", label))
		}
	}
	t := c.Theme()
	size("Lyrics", label, &o.Height, t.Space(48))
	now := -1
	for i, l := range lines {
		if l.At <= pos {
			now = i
		}
	}
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.ScrollView().Style(s.Width(s.Fill), s.Height(o.Height)).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.Local(root, "line", func() int { return -2 })
	var lit ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(4), t.Space(2))).Children(func() {
			for i, l := range lines {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				fg := s.Palette.TextMuted
				switch {
				case i == now:
					fg = s.Palette.Text
				case i < now:
					fg = s.Palette.TextMuted.Alpha(0.55)
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(1.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Text(l.Text).Style(s.FontSize(t.Rem(1.15)), s.FontWeight(s.Bold))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				row.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get))
				pose := s.Transform{}
				if i == now {
					pose.Scale = 1.04
					lit = row
				}
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
				row.Style(s.Origin(0, 0.5)).AnimatePose(pose, ui.Snappy)
			}
		})
	})
	if now != *last {
		*last = now
		if now >= 0 {
			lit.ScrollIntoView()
		}
	}
	return root
}
