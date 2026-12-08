package project

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IssueAction is an issue header action.
type IssueAction uint8

const (
	IssueNone IssueAction = iota
	IssueEdit
	IssueClose
)

// IssueHeaderOptions are the issue actions, states and priorities.
type IssueHeaderOptions struct{ Edit, Close, Todo, Doing, Done, Urgent, High, Medium, Low string }

// IssueHeader shows key, title, status, and actions.
func IssueHeader(issue Issue, status TaskStatus, action *IssueAction, o IssueHeaderOptions) ui.Element {
	c := ui.Current()
	validIssue("IssueHeader", issue)
	if status > Done || action == nil || *action > IssueClose {
		panic("project: IssueHeader has invalid data")
	}
	def(&o.Edit, "Edit")
	def(&o.Close, "Close")
	def(&o.Todo, "To do")
	def(&o.Doing, "Doing")
	def(&o.Done, "Done")
	def(&o.Urgent, "Urgent")
	def(&o.High, "High")
	def(&o.Medium, "Medium")
	def(&o.Low, "Low")
	t := ui.Untrack(c.Theme)
	kind, kindInk := issueLook(t, issue.Type)
	_, stateInk := statusLook(t, status)
	_, levelInk := priorityLook(t, issue.Priority)
	root := card().Style(s.Gap(t.Space(2.5)), s.Padding(t.Space(3)))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
			glyph(kind, 14).Style(s.TextColor(kindInk))
			ui.Text(issue.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			kit.Muted("· "+issue.Type).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			for i, item := range []struct {
				name, glyph string
				action      IssueAction
				ink         s.Color
			}{{o.Edit, "pencil", IssueEdit, s.Palette.Text}, {o.Close, "circle-check", IssueClose, s.Palette.Success}} {
				b := kit.Press(ui.ButtonBase().Label(item.name).Style(s.NoShrink(true), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius))).Key(i)
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				b.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(item.ink)).Children(func() {
						glyph(item.glyph, 14)
						ui.Text(item.name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				})
				b.OnClick(func() {
					*action = item.action

					sound.Play(sound.Tap)
					kit.Log("IssueHeader", "action", "action", item.action)
				})
			}
		})
		ui.Text(issue.Title).Style(s.FontSize(t.Rem(1.15)), s.FontWeight(s.Bold), s.Width(s.Fill))
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Children(func() {
			kit.Arrive(tag(statusText(status, o.Todo, o.Doing, o.Done), stateInk), s.Transform{Scale: 0.8}, 0).Key(status)
			tag(priorityText(issue.Priority, o.Urgent, o.High, o.Medium, o.Low), levelInk)
		})
	})
	return root
}
