package form

import (
	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FormCardOptions tune a FormCard.
type FormCardOptions struct {
	// Description, Submit and Cancel are caller copy.
	Description, Submit, Cancel string
}

// FormCard holds titled fields on a card; it rises in.
func FormCard(title string, o FormCardOptions, content func()) (root, submit, cancel ui.Element) {
	c := ui.Current()
	if title == "" || content == nil {
		panic("form: FormCard needs a title and content")
	}
	def(&o.Submit, "Save")
	def(&o.Cancel, "Cancel")
	t := ui.Untrack(c.Theme)
	root = kit.Arrive(kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Padding(theme.InsetSection.Pad())), s.Transform{Y: t.Space(3)}, 0)
	root.Children(func() {
		ui.Column().Style(s.Gap(t.Space(1))).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.25)))
			if o.Description != "" {
				kit.Muted(o.Description)
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Children(content)
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(t.Space(2))).Children(func() {
			cancel = button.Ghost(o.Cancel)
			submit = button.Solid(o.Submit)
		})
	})
	return root, submit, cancel
}
