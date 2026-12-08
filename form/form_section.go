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
	t := ui.Untrack(c.Theme)
	root := kit.Arrive(ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))), s.Transform{}, 0)
	return root.Children(func() {
		ui.Column().Style(s.Gap(t.Space(1))).Children(func() {
			ui.Text(title).Style(s.FontWeight(600))
			if o.Description != "" {
				kit.Muted(o.Description)
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Children(content)
	})
}
