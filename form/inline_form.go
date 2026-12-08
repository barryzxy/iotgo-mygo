package form

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InlineFormOptions tune an InlineForm.
type InlineFormOptions struct {
	// Placeholder and Submit are caller copy.
	Placeholder, Submit string
}

// InlineForm is an input and a submit for non-blank text.
func InlineForm(label string, value *string, o InlineFormOptions) (root, send ui.Element) {
	c := ui.Current()
	if label == "" || value == nil {
		panic("form: InlineForm needs a label and a value")
	}
	def(&o.Submit, "Submit")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
	root.Children(func() {
		edited(root, ui.TextInput(value).Placeholder(o.Placeholder).Label(label).Style(s.Grow(1)))
		send = primary(o.Submit).Disabled(blank(*value))
	})
	kit.Click(send, sound.Send, func() {
		kit.Log("InlineForm", "send", "length", len(*value))
	})
	return root, send
}
