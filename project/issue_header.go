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
	t := c.Theme()
	kind, kindInk := issueLook(t, issue.Type)
	_, stateInk := statusLook(t, status)
	_, levelInk := priorityLook(t, issue.Priority)
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(2.5)), s.Padding(t.Space(3)))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(kindInk) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			glyph(kind, 14).Style(s.TextColor(kindInk))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(issue.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted("· "+issue.Type).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			for i, item := range []struct {
				name, glyph string
				action      IssueAction
				ink         s.Color
			}{{o.Edit, "pencil", IssueEdit, s.Palette.Text}, {o.Close, "circle-check", IssueClose, s.Palette.Success}} {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(item.name).Style(s.NoShrink(true), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy)).Border(1, s.Palette.Border)
				b.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(item.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(item.ink)).Children(func() {
						glyph(item.glyph, 14)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(item.name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				})
				// TODO(mygo 1.0): this handler changes *action, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*action = item.action
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("IssueHeader", "action", "action", item.action)
				})
			}
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(1.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(issue.Title).Style(s.FontSize(t.Rem(1.15)), s.FontWeight(s.Bold), s.Width(s.Fill))
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Children(func() {
			c.Key(status)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(tag(statusText(status, o.Todo, o.Doing, o.Done), stateInk), s.Transform{Scale: 0.8}, 0)
			tag(priorityText(issue.Priority, o.Urgent, o.High, o.Medium, o.Low), levelInk)
		})
	})
	return root
}
