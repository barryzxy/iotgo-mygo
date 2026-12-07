package code

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Note is a numbered remark on one line.
type Note struct {
	Line int
	Text string
}

// Annotated shows code with numbered notes beside its lines.
func Annotated(lang, code string, notes []Note) ui.Element {
	c := ui.Current()
	if code == "" || len(notes) == 0 {
		panic("code: Annotated needs code and notes")
	}
	n := len(linesOf(code))
	byLine := map[int]int{}
	last := 0
	for i, nt := range notes {
		if nt.Line < 1 || nt.Line > n || nt.Line <= last || nt.Text == "" {
			panic(fmt.Sprintf("code: Annotated notes must be ascending lines from 1 to %d with text", n))
		}
		byLine[nt.Line] = i + 1
		last = nt.Line
	}
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Role(ui.RoleGroup).Label(lang)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{}, 0)
	return root.Children(func() {
		codeBody(lang, code, true, func(i int, row ui.Element) {
			if byLine[i+1] > 0 {
				row.Style(s.Background(s.Palette.Accent.Alpha(0.07)))
			}
		}, func(i int) {
			// TODO(mygo 1.0): .Width(t.Space(46)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			margin := ui.Row().Style(s.Width(t.Space(46)), s.NoShrink(true), s.Height(s.Fill), s.Gap(t.Space(2)), s.Padding(0, 0, 0, t.Space(3)), s.BorderColor(s.Palette.
				Border), s.BorderWidth(0, 0, 0, 1))
			m := byLine[i+1]
			if m == 0 {
				return
			}
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(margin, s.Transform{X: t.Space(2)}, time.Duration(m)*80*time.Millisecond).Role(ui.RoleGroup).Label(notes[m-1].Text)
			margin.Children(func() {
				ui.Box().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(strconv.Itoa(m)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(notes[m-1].Text).Style(s.FontSize(t.Rem(0.8)), s.LineHeight(1.4), s.Grow(1), s.MinWidth(0))
			})
		})
	})
}
