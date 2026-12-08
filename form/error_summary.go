package form

import (
	"fmt"
	"time"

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
	// The list is the caller's as the view is made: a summary of errors found
	// later is a summary the caller makes again, which is when it reports.
	if len(errors) > 0 {
		sound.Play(sound.Error)
		kit.Log("ErrorSummary", "errors", "count", len(errors))
	}
	return root.Children(func() {
		if len(errors) == 0 {
			return
		}
		box := ui.Box().Style(s.Width(s.Fill))
		box.Style(ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
			Position:  true, Size: true, Opacity: true,
		}), s.Exit(s.Opacity(0)))
		box.Children(func() {
			feedback.ErrorList(errors, feedback.ErrorListOptions{Title: fmt.Sprintf(o.Title, len(errors))})
		})
	})
}
