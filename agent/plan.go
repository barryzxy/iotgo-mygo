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
	done := 0
	for _, s := range steps {
		if s.Title == "" || s.State > StepFailed {
			panic(fmt.Sprintf("agent: Plan %q step %q needs a title and a known state, got %d", label, s.Title, s.State))
		}
		if s.State == StepDone {
			done++
		}
	}
	def(&o.Format, "%d of %d done")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(3), t.Space(4)), style.Radius(t.Radius), style.Background(style.Palette.
		Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			ui.Text(label).Style(style.FontWeight(style.Bold), style.Grow(1), style.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Format, done, len(steps))).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted))
		})
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			for i, s := range steps {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Stretch)).Role(ui.RoleListItem).Label(s.Title)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(row, style.Transform{Y: t.Space(1.5)}, time.Duration(i)*40*time.Millisecond)
				row.Children(func() {
					ui.Column().Style(style.Align(style.Center)).Children(func() {
						mark(s.State)
						if i < len(steps)-1 {
							// TODO(mygo 1.0): .MinHeight(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							rail := ui.Box().Style(style.Width(2), style.Grow(1), style.MinHeight(t.Space(3)), style.Radius(1))
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
							rail.Background(rail.AnimateColor("rail", t.Border.Mix(t.Success, unit(s.State == StepDone)), ui.Smooth))
						}
					})
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Grow(1), style.Gap(t.Space(0.5)), style.Padding(0, 0, t.Space(3), 0)).Children(func() {
						title := ui.Text(s.Title)
						switch s.State {
						case StepRunning:
							// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
							title.Bold()
						case StepDone:
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							title.TextColor(style.Palette.TextMuted)
						case StepFailed:
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							title.TextColor(style.Palette.Danger)
						}
						if s.Detail != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(s.Detail).Style(style.FontSize(t.Rem(0.8)), style.Wrap(true))
						}
					})
				})
			}
		})
	})
}
