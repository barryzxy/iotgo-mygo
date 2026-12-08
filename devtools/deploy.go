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
	t := ui.Untrack(c.Theme)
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
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(4)), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				tile("rocket", ink, t.Space(9))
				ui.Text(d.Message).Style(style.FontSize(t.Rem(0.9)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0))
				kit.Arrive(kit.Chip(status, ink), style.Transform{Scale: 0.7}, 0).Key(status)
			})
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				EnvBadge(d.Stage, EnvBadgeOptions{Stages: o.Stages})
				ui.Box().Style(style.Padding(t.Space(0.5), t.Space(1.5)), style.Radius(t.Radius*0.6), style.Background(style.Palette.Surface)).Children(func() {
					ui.Text(d.Commit).Style(style.Font("monospace"), style.FontSize(t.Rem(0.72)), style.FontWeight(style.Bold), style.NoShrink(true))
				})
				ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center), style.TextColor(style.Palette.TextMuted)).Children(func() {
					glyph("git-branch", 14)
					ui.Text(d.Branch).Style(style.Font("monospace"), style.FontSize(t.Rem(0.72)), style.NoShrink(true))
				})
				ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
					display.Avatar(d.Author, nil).Style(style.Width(t.Space(6)), style.Height(t.Space(6))).Style(style.FontSize(t.Rem(0.55)), style.NoShrink(true))
					kit.Muted(d.Author).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
				})
			})
			meter(float32(done)/float32(len(d.Steps)), ink)
		})
		list := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)))
		list.Children(func() {
			for i, s := range d.Steps {
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center), style.Padding(t.Space(1.5), t.Space(1))).Key(s.Name)
				kit.Stagger(list, row, i).Children(func() {
					stepMark(s.State)
					name := ui.Text(s.Name).Style(style.FontSize(t.Rem(0.82)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					if s.State == StepPending {
						name.Style(style.TextColor(style.Palette.TextMuted))
					}
					if s.Duration > 0 {
						kit.Muted(took(s.Duration)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.7)), style.NoShrink(true))
					}
				})
			}
		})
	})
	return root
}
