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
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	fade := ui.ElementTransition{Duration: 160 * time.Millisecond, Enter: &ui.Motion{}, Exit: &ui.Motion{}}
	var toggle ui.Element
	root.Children(func() {
		text, key, label := original, "orig", o.Show
		if *showTranslation {
			text, key, label = translated, "trans", o.Hide
		}
		ui.Text(text).Transition(fade).Key(key)
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			toggle = kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(1.5)), s.Radius(999), s.TextColor(s.Palette.
				TextMuted)))
			toggle.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Text.Alpha(0.08 * unit(toggle.Hovered())) }, ui.Snappy).Get)).Children(func() {
				ui.Icon(icon.Must("languages")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(label).Style(s.FontSize(t.Rem(0.75)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	toggle.OnClick(func() {
		*showTranslation = !*showTranslation
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Translate", "translated", *showTranslation)
	})
	return root
}
