package form

import (
	"fmt"
	"time"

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
	root = ui.Box().Style(s.Width(s.Fill))
	root.Children(func() {
		// The panel leaves as the next one arrives: the caller makes this view
		// again for another outcome, as ui.DynamicOn tells.
		panel := ui.Column().Style(s.Width(s.Fill)).Style(ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
			Position:  true, Size: true, Opacity: true,
		}), s.Exit(s.Opacity(0)))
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
