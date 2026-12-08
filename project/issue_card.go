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
	t := ui.Untrack(c.Theme)
	kind, kindInk := issueLook(t, issue.Type)
	level, levelInk := priorityLook(t, issue.Priority)
	root := kit.Lift(kit.Card().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3))).Role(ui.RoleGroup))
	rootHot := kit.
		Hover(root)

	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, 0.5*unit(rootHot.Get())) }, ui.Snappy).Get))
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0).Children(func() {
		tile(kind, kindInk)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Text(issue.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
				kit.Muted(issue.Type).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			})
			ui.Text(issue.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
		})
		ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(levelInk)).Children(func() {
			glyph(level, 14)
			ui.Text(priorityText(issue.Priority, o.Urgent, o.High, o.Medium, o.Low)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
		})
		if issue.Points > 0 {
			kit.Chip(fmt.Sprint(issue.Points), s.Palette.TextMuted)
		}
		if issue.Assignee != "" {
			display.Avatar(issue.Assignee, nil).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.FontSize(t.Rem(0.6))).Tooltip(issue.Assignee)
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
