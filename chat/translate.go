package chat

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TranslateOptions name the toggle.
type TranslateOptions struct {
	Show, Hide string
}

// Translate toggles original and translation; it cross-fades.
func Translate(original, translated string, showTranslation *bool, o TranslateOptions) ui.Element {
	c := ui.Current()
	if original == "" || translated == "" || showTranslation == nil {
		panic("chat: Translate needs an original, a translation and a toggle")
	}
	def(&o.Show, "Show translation")
	def(&o.Hide, "Show original")
	t := c.Theme()
	root := shell(false)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	fade := ui.ElementTransition{Duration: 160 * time.Millisecond, Enter: &ui.Motion{}, Exit: &ui.Motion{}}
	var toggle ui.Element
	root.Children(func() {
		text, key, label := original, "orig", o.Show
		if *showTranslation {
			text, key, label = translated, "trans", o.Hide
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(key)
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		ui.Text(text).Transition(fade)
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			toggle = kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(1.5)), s.Radius(999), s.TextColor(s.Palette.
				TextMuted)))
			toggle.Background(toggle.AnimateColor("bg", s.Palette.Text.Alpha(0.08*unit(toggle.Hovered())), ui.Snappy)).Children(func() {
				ui.Icon(icon.Must("languages")).Size(theme.IconSizePx, theme.IconSizePx)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(label).Style(s.FontSize(t.Rem(0.75)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	if toggle.Clicked() {
		*showTranslation = !*showTranslation
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Translate", "translated", *showTranslation)
	}
	return root
}
