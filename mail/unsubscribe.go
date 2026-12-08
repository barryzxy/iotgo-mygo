package mail

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UnsubscribeOptions word the form and the done note.
type UnsubscribeOptions struct{ Title, Confirm, Done string }

// Unsubscribe confirms a selected reason; cue Success.
func Unsubscribe(reasons []string, reason *string, confirmed *bool, o UnsubscribeOptions) (root, confirm ui.Element) {
	c := ui.Current()
	if len(reasons) == 0 || reason == nil || confirmed == nil {
		panic("mail: Unsubscribe needs reasons and state")
	}
	unique("Unsubscribe", reasons)
	def(&o.Title, "Why are you leaving?")
	def(&o.Confirm, "Unsubscribe")
	def(&o.Done, "You are unsubscribed")
	t := ui.Untrack(c.Theme)
	pick := ptrString(reason)
	done := ptrBool(confirmed)
	// validReason reads the signal, not the field, as the button that guards on
	// it lives past the one pass that builds the rows.
	validReason := func() bool {
		for _, item := range reasons {
			if pick.Get() == item {
				return true
			}
		}
		return false
	}
	root = card()
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(3), t.Space(1), t.Space(3))).Children(func() {
			tile("mail-x", s.Palette.Danger)
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, item := range reasons {
				on := func() bool { return pick.Get() == item }
				b := row(item, on).Disabled(done.Get)
				kit.Stagger(list, b, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						ring := ui.Box().Style(s.Width(t.Space(4.5)), s.Height(t.Space(4.5))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
						ring.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
						// One value drives both axes, so the dot grows round as the
						// reason is picked instead of being rebuilt on the way.
						dot := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
						ring.Children(func() {
							ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.Radius(999), s.Background(s.Palette.Accent)).Style(s.ScaleX(dot.Get), s.ScaleY(dot.Get))
						})
						ui.Text(item).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
					})
				}).Key(item)
				kit.Click(b, sound.Select, func() {
					if done.Peek() || on() {
						return
					}
					pick.Set(item)
					root.SetChanged()
					kit.Log("Unsubscribe", "reason", "index", i)
				})
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(3), t.Space(3))).Children(func() {
			// The done note arrives in place of nothing once the state moves, so
			// the view stays assembled and only the note shows up.
			ui.Show(done.Get, func() {
				note := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.
					Success.Alpha(0.12)), s.TextColor(s.Palette.
					Success))
				kit.Arrive(note, s.Transform{Y: t.Space(1)}, 0).Children(func() {
					glyph("circle-check", 16)
					ui.Text(o.Done).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				})
			})
			confirm = kit.Press(ui.ButtonBase().Label(o.Confirm).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.TextColor(s.Palette.
				AccentText)).Disabled(func() bool { return !validReason() || done.Get() })).Key("confirm")
			hot := kit.Hover(confirm)
			confirm.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Danger.Mix(t.Text, 0.12*unit(hot.Get())) }, ui.Snappy).Get))
			confirm.Children(func() {
				ui.Text(o.Confirm).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold))
			})
		})
	})
	confirm.OnClick(func() {
		if !validReason() || done.Peek() {
			return
		}
		done.Set(true)
		confirm.SetChanged()
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log("Unsubscribe", "confirmed")
	})
	return root, confirm
}
