package learn

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Course is a course with lessons done of total.
type Course struct {
	Title, Author, Level string
	Lessons, Done        int
	Minutes              int
	Cover                ui.ImageSource
}

// CourseCardOptions word the card; Lessons and Time take counts.
type CourseCardOptions struct{ Lessons, Lesson, Time, Short, Progress, Complete string }

// CourseCard shows a course with its cover and progress.
func CourseCard(k Course, o CourseCardOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(k.Title) == "" || strings.TrimSpace(k.Author) == "" || k.Lessons < 1 || k.Done < 0 || k.Done > k.Lessons || k.Minutes < 0 {
		panic(fmt.Sprintf("learn: CourseCard %q needs an author, lessons and 0 <= done <= lessons", k.Title))
	}
	def(&o.Lessons, "%d lessons")
	def(&o.Lesson, "1 lesson")
	def(&o.Time, "%dh %02dm")
	def(&o.Short, "%d min")
	def(&o.Progress, "%d%% complete")
	def(&o.Complete, "Completed")
	t := c.Theme()
	done := k.Done == k.Lessons
	root := card().Style(s.Overflow(s.Clip))
	root.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		band := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(28)), s.Overflow(s.Clip), s.Background(s.Palette.Accent.Alpha(0.16)))
		band.Children(func() {
			if k.Cover != nil {
				ui.Image(k.Cover).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			} else {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.Accent)).Children(func() { glyph("graduation-cap", 40) })
			}
			if k.Level != "" {
				// TODO(mygo 1.0): .Left(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Top(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Position(s.Absolute), s.Left(t.Space(3)), s.Top(t.Space(3))).Children(func() { kit.Chip(k.Level, s.Palette.Accent) })
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3.5))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(k.Title).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill))
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				display.Avatar(k.Author, nil).Style(s.Width(t.Space(6)), s.Height(t.Space(6)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(k.Author).Style(s.FontSize(t.Rem(0.76)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
			})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
				glyph("book-open", 14)
				count := fmt.Sprintf(o.Lessons, k.Lessons)
				if k.Lessons == 1 {
					count = o.Lesson
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(count).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true))
				dot()
				glyph("clock", 14)
				span := fmt.Sprintf(o.Short, k.Minutes)
				if k.Minutes >= 60 {
					span = fmt.Sprintf(o.Time, k.Minutes/60, k.Minutes%60)
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(span).Style(s.FontSize(t.Rem(0.72)), s.MinWidth(0), s.SingleLine(true))
			})
			ink := s.Palette.Accent
			if done {
				ink = s.Palette.Success
			}
			meter(float32(float64(k.Done)/float64(k.Lessons)), ink)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(done)
				if done {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.Success)).Children(func() {
						glyph("circle-check", 14)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(o.Complete).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				} else {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprintf(o.Progress, percent(k.Done, k.Lessons))).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.NoShrink(true))
				}
			})
		})
	})
	return root
}
