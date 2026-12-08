package form

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConsentOptions tune a Consent.
type ConsentOptions struct {
	// Submit labels the button the check enables.
	Submit string
}

// Consent is a terms check that enables its submit button.
func Consent(terms string, agreed *bool, o ConsentOptions) (root, submit ui.Element) {
	c := ui.Current()
	if terms == "" || agreed == nil {
		panic("form: Consent needs terms and a value")
	}
	def(&o.Submit, "Continue")
	t := c.Theme()
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	root.Children(func() {
		edited(root, choice.Check(terms, agreed))
		submit = primary(o.Submit).Disabled(!*agreed)
	})
	kit.Click(submit, sound.Tap, func() {
		kit.Log("Consent", "submit")
	})
	return root, submit
}
