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
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Padding(t.Space(2), t.Space(3), t.Space(1), t.Space(3))).Children(func() {
			ui.Box().Style(style.Grow(1))
			for _, ch := range []struct{ name, mark string }{{o.Email, "mail"}, {o.Push, "bell"}} {
				ui.Row().Style(style.Width(col), style.NoShrink(true), style.Gap(t.Space(1)), style.Justify(style.Center), style.Align(style.Center), style.TextColor(style.Palette.TextMuted)).Children(func() {
					glyph(ch.mark, 12)
					ui.Text(ch.name).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.NoShrink(true))
				})
			}
		})
		list := ui.Column().Style(style.Width(style.Fill), style.Padding(0, 0, t.Space(1.5), 0))
		list.Children(func() {
			for i, setting := range *settings {
				line := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Padding(t.Space(2), t.Space(3))).Key(setting.Event)
				kit.Stagger(list, line, i).Children(func() {
					ui.Text(setting.Event).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0))
					channels := []struct {
						label string
						value *bool
					}{{o.Email, &(*settings)[i].Email}, {o.Push, &(*settings)[i].Push}}
					for j, channel := range channels {
						ui.Row().Style(style.Width(col), style.NoShrink(true), style.Justify(style.Center)).Children(func() {
							b := toggle(fmt.Sprintf(o.Toggle, setting.Event, channel.label), *channel.value)
							b.OnClick(func() {
								*channel.value = !*channel.value
								root.SetChanged()
								sound.Play(sound.Toggle)
								kit.Log("NotificationSettings", "toggled", "event", i, "channel", j, "on", *channel.value)
							})
						}).Key(j)
					}
				})
			}
		})
	})
	return root
}
