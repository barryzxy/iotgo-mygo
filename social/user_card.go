package social

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UserCard reveals a user hover card; cue Toggle.
func UserCard(user User, open *bool) ui.Element {
	c := ui.Current()
	validUser("UserCard", user)
	if open == nil {
		panic("social: UserCard " + user.Name + " needs state")
	}
	t := ui.Untrack(c.Theme)
	shown := ptrBool(open)
	//// The card follows the pointer as much as the click, so hover needs
	//// a signal of its own for the branch below to read it each
	//// frame.
	hovered := ui.NewSignal(false)
	root := ui.Column().Style(s.Gap(t.Space(2)), s.Align(s.Start)).Role(ui.RoleGroup)
	root.OnHover(hovered.Set)
	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(user.Name).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2), t.Space(0.5), t.Space(0.5)), s.Radius(999)).Checked(shown))
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return t.Background.Mix(s.Palette.Accent.Alpha(0.1), max(unit(hovered.Get()), unit(shown.Get())))
		}, ui.Snappy).Get))
		b.Children(func() {
			avatar(user, t.Space(6))
			ui.Text(user.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.NoShrink(true))
		})
		b.OnClick(func() {
			shown.Set(!shown.Get())
			sound.Play(sound.Toggle)
			kit.Log("UserCard", "open", shown.Get())
		})
		ui.Column().Children(func() {
			// Show reads both signals in one binding, so the card stays while the
			// pointer is on the row even after the click closes it.
			ui.Show(func() bool { return shown.Get() || hovered.Get() }, func() {
				pop := ui.Column().Style(s.Width(t.Space(72)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background), s.Overflow(s.Clip), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: s.Palette.
					Text.Alpha(0.14)})).Style(kit.Enter)
				pop.Children(func() {
					cover := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(14)), s.Overflow(s.Clip))
					cover.Children(func() {
						if user.Cover != nil {
							ui.Image(func() ui.ImageSource { return user.Cover }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
						}
					})
					if user.Cover == nil {
						cover.Style(s.Background(s.Palette.Accent.Alpha(0.2)))
					}
					ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(0, t.Space(3), t.Space(3), t.Space(3))).Children(func() {
						ui.Box().Style(s.Margin(-t.Space(6), 0, 0, 0), s.Padding(t.Space(0.75)), s.Radius(999), s.Background(s.Palette.Background), s.AlignSelf(s.Start)).
							Children(func() { avatar(user, t.Space(12)) })
						ui.Text(user.Name).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill))
						kit.Muted(user.Handle).Style(s.FontSize(t.Rem(0.78)))
						if user.Bio != "" {
							ui.Text(user.Bio).Style(s.FontSize(t.Rem(0.82)), s.Width(s.Fill))
						}
					})
				})
			})
		}).Key("card")
	})
	return root
}
