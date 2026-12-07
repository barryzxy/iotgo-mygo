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
	t := c.Theme()
	b := kit.Press(ui.ButtonBase().Label(label).Size(t.Space(6), t.Space(6)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(b, "open", func() bool { return false })
	ink := s.Palette.TextMuted
	if *open || b.Hovered() {
		ink = s.Palette.Accent
	}
	b.TextColor(b.AnimateColor("ink", ink, ui.Snappy)).Expanded(*open).Children(func() {
		ui.Icon(icon.Must("circle-question-mark")).Size(theme.IconSizePx, theme.IconSizePx)
	})
	if b.Clicked() {
		if *open = !*open; *open {
			sound.Play(sound.Open)
			kit.Log("HelpPopover", "open")
		}
	}
	ui.Popover(b, open, func() {
		// TODO(mygo 1.0): .MaxWidth(t.Rem(18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(help).Style(s.MaxWidth(t.Rem(18)))
	})
	return b
}
