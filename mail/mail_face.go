package mail

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mailFace is a message's avatar, sender, subject, preview and time.
func mailFace(m Mail) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		dot := ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1.5))).Style(s.NoShrink(true), s.Radius(999))
		dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(unit(m.Unread)) }, ui.Snappy).Get))
		avatar(m.Sender, 9)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				sender := ui.Text(m.Sender).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				if m.Attached {
					glyph("paperclip", 12).Style(s.TextColor(s.Palette.TextMuted))
				}
				when := kit.Muted(m.Time).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
				if m.Unread {
					sender.Style(s.FontWeight(s.Bold))
					when.Style(s.FontWeight(s.Bold)).Style(s.TextColor(s.Palette.Accent))
				}
			})
			subject := ui.Text(m.Subject).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			if m.Unread {
				subject.Style(s.FontWeight(s.Bold))
			}
			if m.Preview != "" {
				kit.Muted(m.Preview).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			}
		})
	})
}
