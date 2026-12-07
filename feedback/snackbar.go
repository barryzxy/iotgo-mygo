package feedback

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Snackbar is a dark action bar that slides up.
func Snackbar(message, action string, open *bool) (root, act ui.Element) {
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
	root = ui.Column().Style(s.Align(s.Center), s.Width(s.Fill))
	root.Children(func() {
		if !*open {
			return
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("bar")
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		bar := ui.Row().Style(s.Gap(t.Space(4)), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius), s.Background(fill), s.TextColor(ink), s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 20, Spread: 0, Color: kit.Shade(0.2)})).Role(ui.RoleStatus).Label(message)
		if once(bar) {
			sound.Play(sound.Notify)
			kit.Log("Snackbar", "shown")
		}
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		kit.Arrive(bar, s.Transform{Y: t.Space(6)}, 0).Transition(ui.ElementTransition{Exit: &ui.Motion{Y: t.Space(6)}})
		bar.Children(func() {
			ui.Text(message)
			if action == "" {
				return
			}
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			act = ui.ButtonBase().Label(action).Style(s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius))
			bg := s.Color{}
			if act.Hovered() {
				bg = ink.Alpha(0.12)
			}
			act.Background(act.AnimateColor("bg", bg, quick)).TextColor(t.Accent.Mix(ink, 0.35))
			kit.Press(act).Children(func() { ui.Text(action).Style(s.FontWeight(s.Bold)) })
			if kit.Clicked(act, sound.Tap) {
				*open = false
				root.SetChanged()
				kit.Log("Snackbar", "action")
			}
		})
	})
	return root, act
}
