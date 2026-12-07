package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ParticipantsOptions word the card and the speaking mark.
type ParticipantsOptions struct{ Title, Speaking, Muted string }

// Participants lists call participants with mute marks.
func Participants(participants []Participant, o ParticipantsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "In this call")
	def(&o.Speaking, "Speaking")
	def(&o.Muted, "Muted")
	if len(participants) == 0 {
		panic(fmt.Sprintf("mail: Participants %q needs people", o.Title))
	}
	ids := make([]string, len(participants))
	for i, p := range participants {
		if p.Name == "" {
			panic(fmt.Sprintf("mail: Participants person %q needs a name", p.ID))
		}
		ids[i] = p.ID
	}
	unique("Participants", ids)
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("users", o.Title, func() { kit.Chip(fmt.Sprint(len(participants)), s.Palette.TextMuted) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5))).Role(ui.RoleList)
		list.Children(func() {
			for i, p := range participants {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(p.ID)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				line := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				line.Background(line.AnimateColor("bg", t.Background.Mix(s.Palette.Accent.Alpha(0.08), unit(p.Speaking)), ui.Snappy))
				kit.Stagger(list, line, i).Children(func() {
					ring := ui.Box().Size(t.Space(9), t.Space(9)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					ring.Border(t.Space(0.5), ring.AnimateColor("ring", s.Palette.Accent.Alpha(unit(p.Speaking)), ui.Snappy))
					ring.Children(func() { avatar(p.Name, 7) })
					// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(p.Name).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						switch {
						case p.Speaking:
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(o.Speaking).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.Accent))
						case p.Muted:
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(o.Muted).Style(s.FontSize(t.Rem(0.7)))
						}
					})
					switch {
					case p.Muted:
						glyph("mic-off", 16).Style(s.TextColor(s.Palette.Danger))
					case p.Speaking:
						glyph("audio-lines", 16).Style(s.TextColor(s.Palette.Accent))
					default:
						glyph("mic", 16).Style(s.TextColor(s.Palette.TextMuted))
					}
				})
			}
		})
	})
	return root
}
