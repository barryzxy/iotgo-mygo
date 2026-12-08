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
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	// 勾选控件写的是宿主指针，按钮要跟着它走：复选一下翻转一次，按钮读信号，
	// 选框一变它就亮。不读 *agreed，因为控件把值抄回指针是在回调之后。
	on := ui.NewSignal(*agreed)
	root.Children(func() {
		choice.Check(terms, agreed).OnChange(func() { on.Set(!on.Peek()) })
		submit = primary(o.Submit).Disabled(func() bool { return !on.Get() })
	})
	kit.Click(submit, sound.Tap, func() {
		kit.Log("Consent", "submit")
	})
	return root, submit
}
