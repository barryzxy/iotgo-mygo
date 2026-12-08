package code

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BlameLine is one line of blame.
type BlameLine struct {
	Author, Text string
	At           time.Time
}

// BlameOptions tune a Blame.
type BlameOptions struct {
	// Lang highlights the code; empty leaves it plain.
	Lang      string
	FormatAge func(age time.Duration) string
}

// Blame shows code beside who changed each line and when.
func Blame(label string, lines []BlameLine, o BlameOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(lines) == 0 {
		panic(fmt.Sprintf("code: Blame %q needs a label and lines", label))
	}
	oldest, newest := lines[0].At, lines[0].At
	for _, l := range lines {
		if l.Author == "" || l.At.IsZero() {
			panic(fmt.Sprintf("code: Blame %q needs an author and time in every line", label))
		}
		if l.At.Before(oldest) {
			oldest = l.At
		}
		if l.At.After(newest) {
			newest = l.At
		}
	}
	if o.FormatAge == nil {
		o.FormatAge = age
	}
	t := c.Theme()
	span := newest.Sub(oldest)
	h := newHighlighter(o.Lang)
	state := uint64(0)
	digits := float32(len(strconv.Itoa(len(lines))))
	root := ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		for i, l := range lines {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			var spans []ui.Span
			spans, state = h.line(state, l.Text)
			first := i == 0 || lines[i-1].Author != l.Author || !lines[i-1].At.Equal(l.At)
			heat := float32(1)
			if span > 0 {
				heat = float32(l.At.Sub(oldest)) / float32(span)
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(3), 0, 0))
			if first && i > 0 {
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				row.Style(s.BorderWidth(1, 0, 0, 0)).Style(s.BorderColor(s.Palette.Border))
			}
			kit.Stagger(root, row, i).Children(func() {
				// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.15 + 0.85*heat)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(3), s.Height(s.Fill), s.NoShrink(true), s.Background(s.Palette.Accent.Alpha(0.15+0.85*heat)))
				// TODO(mygo 1.0): .Width(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(t.Space(36)), s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.75), 0)).Children(func() {
					if !first {
						return
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.55)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					display.Avatar(l.Author, nil).Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.FontSize(t.Rem(0.55)), s.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(l.Author).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.FormatAge(c.Now().Sub(l.At))).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(s.Palette.TextMuted.Alpha(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(2 * digits)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(strconv.Itoa(i+1)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted.Alpha(0.7)), s.Width(t.Space(2*digits)), s.NoShrink(true), s.TextAlign(s.End))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Spans(spans).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.LineHeight(1.6), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
		}
	})
	return root
}
