package devtools

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeployStep is one pipeline step.
type DeployStep struct {
	Name     string
	State    StepState
	Duration time.Duration
}

// DeployInfo is one deploy of a commit to a stage.
type DeployInfo struct {
	Commit, Message, Author, Branch string
	Stage                           Stage
	Steps                           []DeployStep
}

// DeployOptions word the card; Stages names the four stages.
type DeployOptions struct {
	Running, Ready, Failed, Queued string
	Stages                         [4]string
}

// Deploy is a deploy card with its steps.
func Deploy(d DeployInfo, o DeployOptions) ui.Element {
	c := ui.Current()
	if d.Commit == "" || d.Message == "" || d.Author == "" || d.Branch == "" || len(d.Steps) == 0 {
		panic(fmt.Sprintf("devtools: Deploy %q needs a commit, message, author, branch and steps", d.Commit))
	}
	validStage("Deploy", d.Stage)
	names := make([]string, len(d.Steps))
	done, failed, running := 0, false, false
	for i, s := range d.Steps {
		if s.State < StepPending || s.State > StepFailed || s.Duration < 0 {
			panic(fmt.Sprintf("devtools: Deploy step %q needs a state and non-negative duration", s.Name))
		}
		names[i] = s.Name
		switch s.State {
		case StepDone:
			done++
		case StepFailed:
			failed = true
		case StepRunning:
			running = true
		}
	}
	unique("Deploy", names)
	def(&o.Running, "Building")
	def(&o.Ready, "Ready")
	def(&o.Failed, "Failed")
	def(&o.Queued, "Queued")
	t := c.Theme()
	status, ink := o.Queued, style.Palette.TextMuted
	switch {
	case failed:
		status, ink = o.Failed, style.Palette.Danger
	case done == len(d.Steps):
		status, ink = o.Ready, style.Palette.Success
	case running || done > 0:
		status, ink = o.Running, style.Palette.Accent
	}
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(4)), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				tile("rocket", ink, t.Space(9))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(d.Message).Style(style.FontSize(t.Rem(0.9)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0))
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(status)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(status, ink), style.Transform{Scale: 0.7}, 0)
			})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				EnvBadge(d.Stage, EnvBadgeOptions{Stages: o.Stages})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Padding(t.Space(0.5), t.Space(1.5)), style.Radius(t.Radius*0.6), style.Background(style.Palette.Surface)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(d.Commit).Style(style.Font("monospace"), style.FontSize(t.Rem(0.72)), style.FontWeight(style.Bold), style.NoShrink(true))
				})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center), style.TextColor(style.Palette.TextMuted)).Children(func() {
					glyph("git-branch", 14)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(d.Branch).Style(style.Font("monospace"), style.FontSize(t.Rem(0.72)), style.NoShrink(true))
				})
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.55)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					display.Avatar(d.Author, nil).Size(t.Space(6), t.Space(6)).Style(style.FontSize(t.Rem(0.55)), style.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(d.Author).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
				})
			})
			meter(float32(done)/float32(len(d.Steps)), ink)
		})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)))
		list.Children(func() {
			for i, s := range d.Steps {
				c.Key(s.Name)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center), style.Padding(t.Space(1.5), t.Space(1)))
				kit.Stagger(list, row, i).Children(func() {
					stepMark(s.State)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					name := ui.Text(s.Name).Style(style.FontSize(t.Rem(0.82)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					if s.State == StepPending {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						name.TextColor(style.Palette.TextMuted)
					}
					if s.Duration > 0 {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(took(s.Duration)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.7)), style.NoShrink(true))
					}
				})
			}
		})
	})
	return root
}
