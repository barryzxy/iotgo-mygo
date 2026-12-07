package form

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FormSectionOptions tune a FormSection.
type FormSectionOptions struct {
	// Description is caller copy under the title.
	Description string
}

// FormSection groups fields under a title; it fades in.
func FormSection(title string, o FormSectionOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || content == nil {
		panic("form: FormSection needs a title and content")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	root := kit.Arrive(ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))), s.Transform{}, 0)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Gap(t.Space(1))).Children(func() {
			ui.Text(title).Style(s.FontWeight(600))
			if o.Description != "" {
				kit.Muted(o.Description)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Children(content)
	})
}
