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
	t := ui.Untrack(c.Theme)
	root := shell(false)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	// 原话和译文交替出现：各自带着进出场，换的是 key，交叉淡入交给 Transition。
	shown := host(showTranslation)
	action := func() string {
		if shown.Get() {
			return o.Hide
		}
		return o.Show
	}
	var toggle ui.Element
	root.Children(func() {
		ui.Show(func() bool { return !shown.Get() }, func() {
			ui.Text(original).Key("orig").Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}}), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		})
		ui.Show(shown.Get, func() {
			ui.Text(translated).Key("trans").Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}}), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			toggle = kit.Press(ui.ButtonBase().Label(action).Tooltip(action).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(1.5)), s.Radius(999), s.TextColor(s.Palette.
				TextMuted)))
			tHot := kit.Hover(toggle)
			toggle.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Text.Alpha(0.08 * unit(tHot.Get())) }, ui.Snappy).Get)).Children(func() {
				ui.Icon(icon.Must("languages")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(action).Style(s.FontSize(t.Rem(0.75)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	toggle.OnClick(func() {
		shown.Set(!shown.Peek())
		sound.Play(sound.Toggle)
		kit.Log("Translate", "translated", shown.Peek())
	})
	return root
}
