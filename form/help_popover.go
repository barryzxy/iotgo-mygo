package form

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HelpPopover is a "?" button opening help in a popover.
func HelpPopover(label, help string) ui.Element {
	c := ui.Current()
	if label == "" || help == "" {
		panic("form: HelpPopover needs a label and help")
	}
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
	bHot := kit.Hover(b)
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	// The button reads the two signals, so it lights as it opens and as the
	// pointer crosses it, without the form drawing it again.
	ink := func() s.Color {
		if open.Get() || bHot.Get() {
			return s.Palette.Accent
		}
		return s.Palette.TextMuted
	}
	b.Style(s.TextColor(ui.AnimateColorTo(ink, ui.Snappy).Get)).Expanded(open.Get).Children(func() {
		ui.Icon(icon.Must("circle-question-mark")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
	})
	b.OnClick(func() {
		if open.Peek() {
			open.Set(false)
			return
		}
		open.Set(true)
		sound.Play(sound.Open)
		kit.Log("HelpPopover", "open")
	})
	ui.Popover(b, open, func(panel ui.Element) {
		panel.Style(s.Padding(t.Space(2))).Children(func() {
			ui.Text(help).Style(s.MaxWidth(t.Rem(18)))
		})
	})
	return b
}
