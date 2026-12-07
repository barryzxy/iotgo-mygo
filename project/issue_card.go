package project

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Issue is one project issue; Assignee and Points are optional.
type Issue struct {
	Key, Title, Type, Assignee string
	Priority                   PriorityLevel
	Points                     int
}

// IssueCardOptions are the priority labels.
type IssueCardOptions struct{ Urgent, High, Medium, Low string }

// IssueCard shows key, title, type icon, and priority.
func IssueCard(issue Issue, o IssueCardOptions) ui.Element {
	c := ui.Current()
	validIssue("IssueCard", issue)
	def(&o.Urgent, "Urgent")
	def(&o.High, "High")
	def(&o.Medium, "Medium")
	def(&o.Low, "Low")
	t := c.Theme()
	kind, kindInk := issueLook(t, issue.Type)
	level, levelInk := priorityLook(t, issue.Priority)
	root := kit.Lift(kit.Card().FillWidth().Row().Gap(t.Space(3)).AlignItems(s.Center).Padding(t.Space(2.5), t.Space(3)).Role(ui.RoleGroup))
	root.Background(root.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, 0.5*unit(root.Hovered())), ui.Snappy))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0).Children(func() {
		tile(kind, kindInk)
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(issue.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
				kit.Muted(issue.Type).FontSize(t.Rem(0.7)).Shrink(0)
			})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(issue.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(levelInk) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(levelInk)).Children(func() {
			glyph(level, 14)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(priorityText(issue.Priority, o.Urgent, o.High, o.Medium, o.Low)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
		})
		if issue.Points > 0 {
			kit.Chip(fmt.Sprint(issue.Points), s.Palette.TextMuted)
		}
		if issue.Assignee != "" {
			display.Avatar(issue.Assignee, nil).Size(t.Space(6), t.Space(6)).FontSize(t.Rem(0.6)).Tooltip(issue.Assignee)
		}
	})
	return root
}

func validIssue(component string, issue Issue) {
	if issue.Key == "" || issue.Title == "" || issue.Type == "" || issue.Priority > Low || issue.Points < 0 {
		panic(fmt.Sprintf("project: %s has an invalid issue %q", component, issue.Key))
	}
}

// issueLook is an issue type's icon and ink.
func issueLook(t *ui.Theme, kind string) (string, s.Color) {
	switch strings.ToLower(kind) {
	case "bug":
		return "bug", t.Danger
	case "story":
		return "bookmark", t.Success
	case "task":
		return "square-check", t.Accent
	case "epic":
		return "zap", t.Warning
	}
	return "circle-dot", t.TextMuted
}
