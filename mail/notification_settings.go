package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NotificationSetting is one event's channel settings.
type NotificationSetting struct {
	Event       string
	Email, Push bool
}

// NotificationSettingsOptions word the card; Toggle joins event and channel.
type NotificationSettingsOptions struct{ Title, Email, Push, Toggle string }

// NotificationSettings toggles channels by event; cue Toggle.
func NotificationSettings(settings *[]NotificationSetting, o NotificationSettingsOptions) ui.Element {
	c := ui.Current()
	if settings == nil || len(*settings) == 0 {
		panic("mail: NotificationSettings needs settings")
	}
	def(&o.Title, "Notifications")
	def(&o.Email, "Email")
	def(&o.Push, "Push")
	def(&o.Toggle, "%s %s")
	events := make([]string, len(*settings))
	for i, s := range *settings {
		events[i] = s.Event
	}
	unique("NotificationSettings", events)
	t := c.Theme()
	col := t.Space(14)
	root := card()
	root.Children(func() {
		kit.CardHead("bell-ring", o.Title, nil)
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Padding(t.Space(2), t.Space(3), t.Space(1), t.Space(3))).Children(func() {
			ui.Box().Style(style.Grow(1))
			for _, ch := range []struct{ name, mark string }{{o.Email, "mail"}, {o.Push, "bell"}} {
				// TODO(mygo 1.0): .Width(col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(col), style.NoShrink(true), style.Gap(t.Space(1)), style.Justify(style.Center), style.Align(style.Center), style.TextColor(style.Palette.TextMuted)).Children(func() {
					glyph(ch.mark, 12)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(ch.name).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.NoShrink(true))
				})
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Padding(0, 0, t.Space(1.5), 0))
		list.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, setting := range *settings {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(setting.Event)
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				line := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Padding(t.Space(2), t.Space(3)))
				kit.Stagger(list, line, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(setting.Event).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0))
					channels := []struct {
						label string
						value *bool
					}{{o.Email, &(*settings)[i].Email}, {o.Push, &(*settings)[i].Push}}
					for j, channel := range channels {
						c.Key(j)
						// TODO(mygo 1.0): .Width(col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(style.Width(col), style.NoShrink(true), style.Justify(style.Center)).Children(func() {
							b := toggle(fmt.Sprintf(o.Toggle, setting.Event, channel.label), *channel.value)
							// TODO(mygo 1.0): this handler changes *channel.value, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
							b.OnClick(func() {
								*channel.value = !*channel.value
								root.SetChanged()
								sound.Play(sound.Toggle)
								kit.Log("NotificationSettings", "toggled", "event", i, "channel", j, "on", *channel.value)
							})
						})
					}
				})
			}
		})
	})
	return root
}
