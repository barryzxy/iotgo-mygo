package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Chapter is a titled start point in a clip.
type Chapter struct {
	Title string
	At    time.Duration
}

// ChaptersOptions tune a Chapters.
type ChaptersOptions struct{}

// Chapters lists chapters; picking one moves pos to its start.
func Chapters(label string, chapters []Chapter, pos *time.Duration, o ChaptersOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(chapters) == 0 || pos == nil || *pos < 0 {
		panic(fmt.Sprintf("media: Chapters %q needs a label, chapters and a pos not negative", label))
	}
	for i, ch := range chapters {
		if ch.Title == "" || ch.At < 0 || (i > 0 && ch.At <= chapters[i-1].At) {
			panic(fmt.Sprintf("media: Chapters %q chapters need titles and rising starts", label))
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Label(label)
	rows := make([]ui.Element, len(chapters))
	root.Children(func() {
		for i, ch := range chapters {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			rows[i] = kit.Press(ui.ButtonBase().Label(ch.Title).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(rows[i], s.Transform{Y: t.Space(1.5)}, time.Duration(i)*30*time.Millisecond)
		}
	})
	for i, r := range rows {
		if r.Clicked() && *pos != chapters[i].At {
			*pos = chapters[i].At
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("Chapters", "jumped", "index", i)
		}
	}
	now := -1
	for i, ch := range chapters {
		if *pos >= ch.At {
			now = i
		}
	}
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for i, r := range rows {
		on := i == now
		bg, fg := s.Palette.SurfaceHover.Alpha(unit(r.Hovered())), s.Palette.Text
		if on {
			bg, fg = s.Palette.Accent.Alpha(0.1), s.Palette.Accent
		}
		r.Checked(on).Background(r.AnimateColor("bg", bg, ui.Snappy)).Children(func() {
			// TODO(mygo 1.0): .Width(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(clock(chapters[i].At)).Style(s.TextColor(s.Palette.TextMuted), s.Width(t.Space(12)), s.NoShrink(true))
			// TODO(mygo 1.0): .TextColor(r.AnimateColor("fg", fg, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(chapters[i].Title).Style(s.SingleLine(true), s.Grow(1), s.TextColor(r.AnimateColor("fg", fg, ui.Snappy)))
		})
	}
	return root
}
