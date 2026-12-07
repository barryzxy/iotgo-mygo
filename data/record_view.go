package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Section is a titled set of key and value pairs.
type Section struct {
	Title  string
	Fields []Pair
}

// RecordView shows one record's fields in sections; it fades in.
func RecordView(label string, sections []Section) ui.Element {
	c := ui.Current()
	if label == "" || len(sections) == 0 {
		panic(fmt.Sprintf("data: RecordView %q needs sections", label))
	}
	var titles []string
	for _, s := range sections {
		titles = append(titles, s.Title)
	}
	unique("RecordView", label, titles)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(5))).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		for i, s := range sections {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(s.Title)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			sec := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Role(ui.RoleGroup).Label(s.Title)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(sec, style.Transform{Y: t.Space(2)}, time.Duration(i)*60*time.Millisecond).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(s.Title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.8)))
				ui.Column().Style(style.Width(style.Fill)).Dividers(style.Rule{Width: 1, Color: style.Palette.Border}).Children(func() {
					for k, f := range s.Fields {
						c.Key(k)
						// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(1.5), 0)).Children(func() {
							// TODO(mygo 1.0): .Width(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(f.Key).Style(style.Width(t.Space(36)), style.NoShrink(true))
							ui.Text(f.Value).Style(style.Grow(1))
						})
					}
				})
			})
		}
	})
}
