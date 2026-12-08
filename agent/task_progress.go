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
func TaskProgress(label string, steps []string, current func() int, o TaskProgressOptions) ui.Element {
	c := ui.Current()
	cur := current()
	if label == "" || len(steps) == 0 || cur < 0 || cur > len(steps) {
		panic(fmt.Sprintf("agent: TaskProgress %q needs a label, steps and a current step", label))
	}
	for _, s := range steps {
		if s == "" {
			panic(fmt.Sprintf("agent: TaskProgress %q steps must not be empty", label))
		}
	}
	def(&o.Format, "Step %d of %d")
	def(&o.Finished, "Finished")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Role(ui.RoleGroup).Label(label)
	gen := extGen(current)
	return root.Children(func() {
		ui.DynamicOn(gen.Get, func(int) {
			cur := current()
			finished := cur == len(steps)
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				if finished {
					mark(StepDone)
				} else {
					mark(StepRunning)
				}
				ui.Text(label).Style(style.FontWeight(style.Bold), style.Grow(1), style.SingleLine(true))
				kit.Numeric(fmt.Sprintf("%.0f%%", 100*float64(cur)/float64(len(steps)))).Style(style.FontWeight(style.Bold), style.TextColor(style.Palette.Accent))
			})
			feedback.SegmentProgress(label, len(steps), current)
			now := o.Finished
			if !finished {
				now = steps[cur]
			}
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
				ui.Text(now).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.SingleLine(true)).ContentTransition(ui.ContentTransition{})
				kit.Numeric(fmt.Sprintf(o.Format, min(cur+1, len(steps)), len(steps))).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted))
			})
		})
	})
}
