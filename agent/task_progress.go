package agent

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TaskProgressOptions word the step count and the finish.
type TaskProgressOptions struct {
	Format, Finished string
}

// TaskProgress shows the current step and a filling bar.
func TaskProgress(label string, steps []string, current int, o TaskProgressOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(steps) == 0 || current < 0 || current > len(steps) {
		panic(fmt.Sprintf("agent: TaskProgress %q needs a label, steps and a current step", label))
	}
	for _, s := range steps {
		if s == "" {
			panic(fmt.Sprintf("agent: TaskProgress %q steps must not be empty", label))
		}
	}
	def(&o.Format, "Step %d of %d")
	def(&o.Finished, "Finished")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Role(ui.RoleGroup).Label(label)
	finished := current == len(steps)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
			if finished {
				mark(StepDone)
			} else {
				mark(StepRunning)
			}
			ui.Text(label).Style(style.FontWeight(style.Bold), style.Grow(1), style.SingleLine(true))
			kit.Numeric(fmt.Sprintf("%.0f%%", 100*float64(current)/float64(len(steps)))).Style(style.FontWeight(style.Bold), style.TextColor(style.Palette.Accent))
		})
		feedback.SegmentProgress(label, len(steps), current)
		now := o.Finished
		if !finished {
			now = steps[current]
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(now).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Format, min(current+1, len(steps)), len(steps))).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted))
		})
	})
}
