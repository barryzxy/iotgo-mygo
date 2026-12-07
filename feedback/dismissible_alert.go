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

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
var collapse = ui.ElementTransition{Exit: &ui.Motion{Collapse: true}}

// DismissibleAlert is a closable alert that collapses out.
func DismissibleAlert(tone Tone, title, body string, open *bool, o DismissibleAlertOptions) ui.Element {
	c := ui.Current()
	if open == nil {
		panic("feedback: DismissibleAlert needs open state")
	}
	if o.Close == "" {
		o.Close = "Dismiss"
	}
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		if !*open {
			return
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("alert")
		box := alertBox(tone, title, body, func() {
			if kit.Clicked(closer(o.Close), sound.Close) {
				*open = false
				root.SetChanged()
				kit.Log("DismissibleAlert", "closed")
			}
		})
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		kit.Arrive(box, s.Transform{Y: -6}, 0).Transition(collapse)
	})
}
