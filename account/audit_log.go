package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AuditKind is what an audit event touched.
type AuditKind int

const (
	AuditSignIn AuditKind = iota
	AuditChange
	AuditSecurity
	AuditBilling
)

// AuditEvent is one account event.
type AuditEvent struct {
	ID, Actor, Action, Time string
	Kind                    AuditKind
}

// AuditLogOptions word the card.
type AuditLogOptions struct{ Title, Empty string }

// AuditLog lists account events on a timeline.
func AuditLog(events []AuditEvent, o AuditLogOptions) ui.Element {
	c := ui.Current()
	ids := make([]string, len(events))
	for i, e := range events {
		if e.Actor == "" || e.Action == "" || e.Time == "" || e.Kind < AuditSignIn || e.Kind > AuditBilling {
			panic(fmt.Sprintf("account: AuditLog %q needs an actor, action, time and kind", e.ID))
		}
		ids[i] = e.ID
	}
	if len(events) > 0 {
		unique("AuditLog", ids)
	}
	def(&o.Title, "Audit log")
	def(&o.Empty, "No account events yet")
	t := c.Theme()
	looks := []struct {
		mark string
		ink  s.Color
	}{{"log-in", s.Palette.Accent}, {"pencil", s.Palette.TextMuted}, {"shield-alert", s.Palette.Warning}, {"credit-card", s.Palette.Success}}
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("history", o.Title, nil)
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(3), t.Space(4)))
		list.Children(func() {
			if len(events) == 0 {
				empty("history", o.Empty)
			}
			for i, e := range events {
				look := looks[e.Kind]
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(e.ID)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Width(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Width(t.Space(8)), s.NoShrink(true), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .Background(look.ink.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(look.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(look.ink.Alpha(0.14)), s.TextColor(look.ink)).Children(func() { glyph(look.mark, 14) })
						if i < len(events)-1 {
							// TODO(mygo 1.0): .MinHeight(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Style(s.Width(1), s.Grow(1), s.MinHeight(t.Space(3)), s.Background(s.Palette.Border))
						}
					})
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Padding(t.Space(1), 0, t.Space(3), 0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Spans([]ui.Span{{Text: e.Actor, Style: s.FontWeight(700)}, {Text: " " + e.Action}}).Style(s.FontSize(t.Rem(0.85)), s.Wrap(true), s.Width(s.Fill))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(e.Time).Style(s.FontSize(t.Rem(0.75)))
					})
				})
			}
		})
	})
	return root
}
