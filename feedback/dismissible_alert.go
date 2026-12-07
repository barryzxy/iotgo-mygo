package feedback

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DismissibleAlertOptions tune a DismissibleAlert.
type DismissibleAlertOptions struct {
	// Close names the close button; "Dismiss" when empty.
	Close string
}

// DismissibleAlert is a closable alert that collapses out.
func DismissibleAlert(tone Tone, title, body string, open *ui.Signal[bool], o DismissibleAlertOptions) ui.Element {
	if open == nil {
		panic("feedback: DismissibleAlert needs open state")
	}
	if o.Close == "" {
		o.Close = "Dismiss"
	}
	spring := ui.Snappy
	root := ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip), ui.Animate(&ui.Transition{Animation: spring, Size: true}))
	return root.Children(func() {
		ui.Show(open, func() {
			box := alertBox(tone, title, body, func() {
				kit.Click(closer(o.Close), sound.Close, func() {
					open.Set(false)
					kit.Log("DismissibleAlert", "closed")
				})
			}).Key("alert")
			kit.Arrive(box, s.Transform{Y: -6}, 0).Style(collapse)
		})
	})
}
