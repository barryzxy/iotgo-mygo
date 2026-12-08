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
	t := ui.Untrack(c.Theme)
	channels := []struct {
		name, mark string
	}{{o.Email, "mail"}, {o.Push, "bell"}, {o.SMS, "message-square"}}
	cell := t.Space(14)
	root := card().Role(ui.RoleGroup)
	gen := listGen()
	root.Children(func() {
		// 整卡随 gen 重建：任一开关翻转后，同一行的勾选态一起刷新。
		ui.DynamicOn(gen.Get, func(int) {
			kit.CardHead("bell-ring", o.Title, nil)
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2), t.Space(3.5)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).
				Children(func() {
					ui.Box().Style(s.Grow(1))
					for _, ch := range channels {
						ui.Column().Style(s.Width(cell), s.NoShrink(true), s.Gap(t.Space(0.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
							glyph(ch.mark, 14)
							ui.Text(ch.name).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
						})
					}
				})
			list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5)))
			list.Children(func() {
				for i, tp := range *topics {
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(tp.ID)
					rowHot := wireHover(row)
					row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
					}, ui.Snappy).Get))
					kit.Stagger(list, row, i).Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							ui.Text(tp.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill))
							if tp.Detail != "" {
								kit.Muted(tp.Detail).Style(s.FontSize(t.Rem(0.75)), s.Wrap(true), s.Width(s.Fill))
							}
						})
						flags := []*bool{&(*topics)[i].Email, &(*topics)[i].Push, &(*topics)[i].SMS}
						for k, ch := range channels {
							// 勾选态闭包读指针，翻转后由 gen 重建整卡。
							on := func() bool { return *flags[k] }
							b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Label, ch.name, tp.Name)).Style(s.Width(cell), s.NoShrink(true), s.Padding(t.Space(1), 0), s.Radius(t.Radius)).Checked(on))
							bHot := wireHover(b)
							b.Children(func() {
								tick(on, bHot)
							})
							b.OnClick(func() {
								*flags[k] = !on()
								bumpList(gen)
								root.SetChanged()
								sound.Play(sound.Toggle)
								kit.Log("NotifyPrefs", "toggled", "topic", i, "channel", k, "on", *flags[k])
							})
						}
					})
				}
			})
		})
	})
	return root
}
