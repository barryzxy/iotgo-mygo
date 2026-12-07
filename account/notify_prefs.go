package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Topic is one notification topic with its channels.
type Topic struct {
	ID, Name, Detail string
	Email, Push, SMS bool
}

// NotifyPrefsOptions word the card; Label takes channel and topic.
type NotifyPrefsOptions struct{ Title, Email, Push, SMS, Label string }

// NotifyPrefs toggles email, push, and SMS by topic; cue Toggle.
func NotifyPrefs(topics *[]Topic, o NotifyPrefsOptions) ui.Element {
	c := ui.Current()
	if topics == nil || len(*topics) == 0 {
		panic("account: NotifyPrefs needs topics")
	}
	ids := make([]string, len(*topics))
	for i, tp := range *topics {
		if tp.Name == "" {
			panic(fmt.Sprintf("account: NotifyPrefs %q needs a name", tp.ID))
		}
		ids[i] = tp.ID
	}
	unique("NotifyPrefs", ids)
	def(&o.Title, "Notifications")
	def(&o.Email, "Email")
	def(&o.Push, "Push")
	def(&o.SMS, "SMS")
	def(&o.Label, "%s %s")
	t := c.Theme()
	channels := []struct {
		name, mark string
	}{{o.Email, "mail"}, {o.Push, "bell"}, {o.SMS, "message-square"}}
	cell := t.Space(14)
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("bell-ring", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2), t.Space(3.5)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				ui.Box().Style(s.Grow(1))
				for _, ch := range channels {
					// TODO(mygo 1.0): .Width(cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Width(cell), s.NoShrink(true), s.Gap(t.Space(0.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
						glyph(ch.mark, 14)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(ch.name).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				}
			})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5)))
		list.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, tp := range *topics {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(tp.ID)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(tp.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill))
						if tp.Detail != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(tp.Detail).Style(s.FontSize(t.Rem(0.75)), s.Wrap(true), s.Width(s.Fill))
						}
					})
					flags := []*bool{&(*topics)[i].Email, &(*topics)[i].Push, &(*topics)[i].SMS}
					for k, ch := range channels {
						on := *flags[k]
						// TODO(mygo 1.0): .Width(cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Label, ch.name, tp.Name)).Style(s.Width(cell), s.NoShrink(true), s.Padding(t.Space(1), 0), s.Radius(t.Radius)).Checked(on))
						b.Children(func() {
							// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
							tick(on, b.Hovered())
						})
						// TODO(mygo 1.0): this handler changes *flags[k], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						b.OnClick(func() {
							*flags[k] = !on
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("NotifyPrefs", "toggled", "topic", i, "channel", k, "on", !on)
						})
					}
				})
			}
		})
	})
	return root
}
