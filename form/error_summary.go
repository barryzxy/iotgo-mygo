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
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	shown := ui.Local(root, "count", func() int { return 0 })
	if n := len(errors); n > *shown {
		sound.Play(sound.Error)
		kit.Log("ErrorSummary", "errors", "count", n)
	}
	*shown = len(errors)
	return root.Children(func() {
		if len(errors) > 0 {
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			ui.Box().Style(s.Width(s.Fill)).Transition(ui.ElementTransition{Exit: &ui.Motion{}}).Children(func() {
				feedback.ErrorList(errors, feedback.ErrorListOptions{Title: fmt.Sprintf(o.Title, len(errors))})
			})
		}
	})
}
