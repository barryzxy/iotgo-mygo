package form

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TypeToConfirmOptions tune a TypeToConfirm.
type TypeToConfirmOptions struct {
	// Prompt formats the name in; Action labels the button.
	Prompt, Action string
}

// TypeToConfirm enables a destructive action once name is typed exactly.
func TypeToConfirm(name string, typed *string, o TypeToConfirmOptions) (root, confirm ui.Element) {
	c := ui.Current()
	if name == "" || typed == nil {
		panic("form: TypeToConfirm needs a name and a value")
	}
	def(&o.Prompt, "Type %s to confirm.")
	def(&o.Action, "Delete")
	t := c.Theme()
	prompt := fmt.Sprintf(o.Prompt, name)
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	root.Children(func() {
		ui.Text(prompt)
		edited(root, ui.TextInput(typed).Label(prompt).Style(s.Width(s.Fill)))
		confirm = button.Destructive(o.Action).Disabled(*typed != name)
	})
	confirm.OnClick(func() {
		kit.Log("TypeToConfirm", "confirmed")
	})
	return root, confirm
}
