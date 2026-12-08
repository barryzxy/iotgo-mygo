package form

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConditionalField shows content under a switch; its height springs.
func ConditionalField(label string, on *bool, content func()) ui.Element {
	c := ui.Current()
	if label == "" || on == nil || content == nil {
		panic("form: ConditionalField needs a label, a switch and content")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	// The switch writes the caller's bool, so the signal follows it: what the
	// form shows then follows the signal, not a read taken at assembly.
	shown := ptrBool(on)
	return root.Children(func() {
		choice.Switch(label, on).OnChange(func() {
			shown.Set(*on)
			kit.Log("ConditionalField", "toggled", "on", *on)
		})
		ui.Show(shown.Get, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Overflow(s.Clip)).
				Style(ui.Animate(&ui.Transition{Animation: ui.Bouncy, Height: true, Opacity: true}),
					s.Enter(s.Height(0), s.Opacity(0)),
					s.Exit(s.Height(0), s.Opacity(0))).
				Children(content)
		})
	})
}
