package mail

import (
	"fmt"
	"slices"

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
	t := ui.Untrack(c.Theme)
	col := t.Space(14)
	// rows mirrors the host slice: a toggle sets a fresh slice, and a row looks
	// its own event up there, so a reordered list still flips the setting that
	// was pressed rather than the one that took its place.
	rows := ptrSlice(settings, "settings")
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
			// The rows are made once: a toggle writes the host slice and marks the
			// root changed, which is what brings the rows back, so read the mirror
			// once on purpose rather than following it here.
			for i, setting := range rows.Peek() {
				line := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Padding(t.Space(2), t.Space(3))).Key(setting.Event)
				kit.Stagger(list, line, i).Children(func() {
					ui.Text(setting.Event).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0))
					// Each cell reads and flips its own field on the row with its
					// event, the way the value is stored, so identity survives a
					// reorder that moves the row elsewhere.
					type cell struct {
						name string
						on   func(NotificationSetting) bool
						flip func(*NotificationSetting)
					}
					channels := []cell{
						{o.Email, func(v NotificationSetting) bool { return v.Email }, func(v *NotificationSetting) { v.Email = !v.Email }},
						{o.Push, func(v NotificationSetting) bool { return v.Push }, func(v *NotificationSetting) { v.Push = !v.Push }},
					}
					checked := func(ch cell) func() bool {
						return func() bool {
							for _, v := range rows.Get() {
								if v.Event == setting.Event {
									return ch.on(v)
								}
							}
							return false
						}
					}
					for j, channel := range channels {
						ui.Row().Style(style.Width(col), style.NoShrink(true), style.Justify(style.Center)).Children(func() {
							b := toggle(fmt.Sprintf(o.Toggle, setting.Event, channel.name), checked(channel))
							b.OnClick(func() {
								// The host's own slice is the order to write back: it
								// may have moved rows, and the mirror only follows
								// that on the next frame.
								next := slices.Clone(*settings)
								on := false
								for k := range next {
									if next[k].Event != setting.Event {
										continue
									}
									channel.flip(&next[k])
									on = channel.on(next[k])
								}
								rows.Set(next)
								root.SetChanged()
								sound.Play(sound.Toggle)
								kit.Log("NotificationSettings", "toggled", "event", setting.Event, "channel", j, "on", on)
							})
						}).Key(j)
					}
				})
			}
		})
	})
	return root
}
