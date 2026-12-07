package learn

import (
	"fmt"
	"math"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Module is a course module with lessons done of total.
type Module struct {
	Title       string
	Done, Total int
}

// ProgressOptions word the card; Count takes done and total.
type ProgressOptions struct{ Title, Count, Lessons string }

// Progress shows course progress overall and by module.
func Progress(modules []Module, o ProgressOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Course progress")
	if len(modules) == 0 {
		panic(fmt.Sprintf("learn: Progress %q needs modules", o.Title))
	}
	titles := make([]string, len(modules))
	done, total := 0, 0
	for i, m := range modules {
		if m.Total < 1 || m.Done < 0 || m.Done > m.Total || m.Total > math.MaxInt-total {
			panic(fmt.Sprintf("learn: Progress module %q needs 0 <= done <= total and a total that fits", m.Title))
		}
		done += m.Done
		total += m.Total
		titles[i] = m.Title
	}
	unique("Progress", titles)
	def(&o.Count, "%d of %d")
	def(&o.Lessons, "%s lessons done")
	t := c.Theme()
	current := -1
	for i, m := range modules {
		if m.Done < m.Total {
			current = i
			break
		}
	}
	root := card().Role(ui.RoleList)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center), s.Padding(t.Space(4)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ink := s.Palette.Accent
			if done == total {
				ink = s.Palette.Success
			}
			dial(t.Space(20), float32(float64(done)/float64(total)), ink, func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("%d%%", percent(done, total)).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Title).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.Lessons, fmt.Sprintf(o.Count, done, total))).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.MinWidth(0), s.Wrap(true))
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3), t.Space(4), t.Space(4), t.Space(4)))
		list.Children(func() {
			for i, m := range modules {
				full := m.Done == m.Total
				ink := s.Palette.TextMuted
				switch {
				case full:
					ink = s.Palette.Success
				case i == current:
					ink = s.Palette.Accent
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(m.Title))
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Background(ink.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					badge := ui.Box().Size(t.Space(7), t.Space(7)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.14)), s.TextColor(ink))
					badge.Children(func() {
						c.Key(full)
						if full {
							// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
							kit.Arrive(glyph("check", 14), s.Transform{Scale: 0.4}, 0)
						} else {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(fmt.Sprint(i+1)).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true))
						}
					})
					// TODO(mygo 1.0): .Gap(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.25))).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.TextMuted, unit(i > current && current >= 0))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(m.Title).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.TextColor(t.Text.Mix(t.TextMuted, unit(i > current && current >= 0))))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(fmt.Sprintf(o.Count, m.Done, m.Total)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
						})
						meter(float32(float64(m.Done)/float64(m.Total)), ink)
					})
				})
			}
		})
	})
	return root
}
