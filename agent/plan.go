package agent

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PlanStep is one step of a Plan.
type PlanStep struct {
	Title, Detail string
	State         StepState
}

// PlanOptions word the done count.
type PlanOptions struct {
	Format string
}

// Plan shows steps with pending, running and done marks.
func Plan(label string, steps []PlanStep, o PlanOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(steps) == 0 {
		panic(fmt.Sprintf("agent: Plan %q needs a label and steps", label))
	}
	for _, s := range steps {
		if s.Title == "" || s.State > StepFailed {
			panic(fmt.Sprintf("agent: Plan %q step %q needs a title and a known state, got %d", label, s.Title, s.State))
		}
	}
	def(&o.Format, "%d of %d done")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(3), t.Space(4)), style.Radius(t.Radius), style.Background(style.Palette.
		Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Role(ui.RoleList).Label(label)
	gen := extGen(func() string { return planStepsKey(steps) })
	return root.Children(func() {
		ui.DynamicOn(gen.Get, func(int) {
			done := 0
			for _, s := range steps {
				if s.State == StepDone {
					done++
				}
			}
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
				ui.Text(label).Style(style.FontWeight(style.Bold), style.Grow(1), style.SingleLine(true))
				kit.Numeric(fmt.Sprintf(o.Format, done, len(steps))).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted))
			})
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				for i, s := range steps {
					row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Stretch)).Role(ui.RoleListItem).Label(s.Title).Key(i)
					kit.Arrive(row, style.Transform{Y: t.Space(1.5)}, time.Duration(i)*40*time.Millisecond)
					row.Children(func() {
						ui.Column().Style(style.Align(style.Center)).Children(func() {
							mark(s.State)
							if i < len(steps)-1 {
								rail := ui.Box().Style(style.Width(2), style.Grow(1), style.MinHeight(t.Space(3)), style.Radius(1))
								rail.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Success, unit(s.State == StepDone)) }, ui.Smooth).Get))
							}
						})
						ui.Column().Style(style.Grow(1), style.Gap(t.Space(0.5)), style.Padding(0, 0, t.Space(3), 0)).Children(func() {
							title := ui.Text(s.Title)
							switch s.State {
							case StepRunning:
								title.Style(style.FontWeight(style.Bold))
							case StepDone:
								title.Style(style.TextColor(style.Palette.TextMuted))
							case StepFailed:
								title.Style(style.TextColor(style.Palette.Danger))
							}
							if s.Detail != "" {
								kit.Muted(s.Detail).Style(style.FontSize(t.Rem(0.8)), style.Wrap(true))
							}
						})
					})
				}
			})
		})
	})
}
