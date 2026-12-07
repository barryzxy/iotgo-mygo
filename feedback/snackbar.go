package feedback

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Snackbar is a dark action bar that slides up.
func Snackbar(message, action string, open *ui.Signal[bool]) (root, act ui.Element) {
	c := ui.Current()
	if message == "" || open == nil {
		panic("feedback: Snackbar needs a message and open state")
	}
	t := c.Theme()
	fill, ink := s.Palette.Inverse, s.Palette.InverseText
	if fill.A == 0 {
		fill = s.Palette.Text
	}
	if ink.A == 0 {
		ink = s.Palette.Background
	}
	announced := ui.NewSignal(false)
	root = ui.Column().Style(s.Align(s.Center), s.Width(s.Fill))
	root.Children(func() {
		ui.Show(open, func() {
			bar := ui.Row().Style(s.Gap(t.Space(4)), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius), s.Background(fill), s.TextColor(ink), s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 20, Spread: 0, Color: kit.Shade(0.2)})).Role(ui.RoleStatus).Label(message).Key("bar")
			if !announced.Get() {
				announced.Set(true)
				sound.Play(sound.Notify)
				kit.Log("Snackbar", "shown")
			}
			kit.Arrive(bar, s.Transform{Y: t.Space(6)}, 0).Style(exitY(t.Space(6)))
			bar.Children(func() {
				ui.Text(message)
				if action == "" {
					return
				}
				act = ui.ButtonBase().Label(action).Style(
					s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius),
					s.Hover(s.Background(ink.Alpha(0.12))),
					s.TextColor(t.Accent.Mix(ink, 0.35)),
				)
				kit.Press(act).Children(func() { ui.Text(action).Style(s.FontWeight(s.Bold)) })
				kit.Click(act, sound.Tap, func() {
					open.Set(false)
					kit.Log("Snackbar", "action")
				})
			})
		})
	})
	_ = c
	return root, act
}