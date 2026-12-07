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
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(b, "open", func() bool { return false })
	ink := s.Palette.TextMuted
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if *open || b.Hovered() {
		ink = s.Palette.Accent
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get)).Expanded(*open).Children(func() {
		ui.Icon(icon.Must("circle-question-mark")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
	})
	// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		if *open = !*open; *open {
			sound.Play(sound.Open)
			kit.Log("HelpPopover", "open")
		}
	})
	ui.Popover(b, open, func() {
		// TODO(mygo 1.0): .MaxWidth(t.Rem(18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(help).Style(s.MaxWidth(t.Rem(18)))
	})
	return b
}
