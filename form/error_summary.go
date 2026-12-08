package form

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ErrorSummaryOptions tune an ErrorSummary.
type ErrorSummaryOptions struct {
	// Title formats the error count in.
	Title string
}

// ErrorSummary counts the form's errors; each focuses its field.
func ErrorSummary(errors []feedback.FormError, o ErrorSummaryOptions) ui.Element {
	def(&o.Title, "Fix %d problems")
	root := ui.Column().Style(s.Width(s.Fill))
	shown := ui.NewSignal[int](0)
	if n := len(errors); n > shown.Peek() {
		sound.Play(sound.Error)
		kit.Log("ErrorSummary", "errors", "count", n)
	}
	shown.Set(len(errors))
	return root.Children(func() {
		if len(errors) > 0 {
			ui.Box().Style(s.Width(s.Fill)).Transition(ui.ElementTransition{Exit: &ui.Motion{}}).Children(func() {
				feedback.ErrorList(errors, feedback.ErrorListOptions{Title: fmt.Sprintf(o.Title, len(errors))})
			})
		}
	})
}
