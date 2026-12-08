package form

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/feedback"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Outcome is where a submitted form stands.
type Outcome int

// Outcomes of a submission.
const (
	Pending Outcome = iota
	Succeeded
	Failed
)

// FormResultOptions tune a FormResult.
type FormResultOptions struct {
	// Copy for the success and error panels.
	SuccessTitle, SuccessText, Done, ErrorTitle, ErrorText, Retry string
}

// FormResult swaps the form for a success or error panel.
func FormResult(outcome Outcome, o FormResultOptions, content func()) (root, action ui.Element) {
	if content == nil || outcome < Pending || outcome > Failed {
		panic(fmt.Sprintf("form: FormResult needs content and a known outcome, not %d", outcome))
	}
	def(&o.SuccessTitle, "Sent")
	def(&o.SuccessText, "We got it. Thank you.")
	def(&o.Done, "Done")
	def(&o.ErrorText, "We could not send it. Try again.")
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	swap := ui.ElementTransition{Exit: &ui.Motion{Opacity: 0}}
	root = ui.Box().Style(s.Width(s.Fill))
	root.Children(func() {
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		panel := ui.Column().Key(outcome).Style(s.Width(s.Fill)).Transition(swap)
		panel.Children(func() {
			switch outcome {
			case Succeeded:
				_, action = feedback.SuccessState(o.SuccessTitle, o.SuccessText, o.Done)
			case Failed:
				_, action = feedback.ErrorState(o.ErrorText, feedback.ErrorStateOptions{Title: o.ErrorTitle, Retry: o.Retry})
			default:
				content()
			}
		})
	})
	return root, action
}
