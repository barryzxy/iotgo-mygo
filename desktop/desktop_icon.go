package desktop

import (
	"fmt"
	"math"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DesktopIcon selects on click; opening bumps opened; cue Open.
func DesktopIcon(name, mark string, selected *bool, opened *int) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || mark == "" || selected == nil || opened == nil || *opened < 0 {
		panic(fmt.Sprintf("desktop: DesktopIcon %q needs an icon, a selection and an open count of 0 or more", name))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Label(name).Style(s.Width(t.Space(22)), s.Padding(t.Space(1.5)), s.Radius(t.Radius), s.Align(s.Center))
	kit.Arrive(b, s.Transform{Scale: 0.85}, 0)
	on := *selected
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		return s.Palette.Border.Alpha(0.4 * unit(b.Hovered() && !on))
	}, ui.Snappy).Get))
	b.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			ic := tile(mark, s.Palette.Accent, t.Space(12)).Style(s.Radius(t.Radius * 1.5))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			ic.Style(s.BorderWidth(2), s.BorderColor(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(unit(on)) }, ui.Snappy).Get))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(19)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			label := ui.Text(name).Style(s.FontSize(t.Rem(0.74)), s.TextAlign(s.Center), s.MaxWidth(t.Space(19)), s.MaxLines(2), s.Padding(0, t.Space(1)), s.Radius(t.Radius*0.5))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			label.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(unit(on)) }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.AccentText, unit(on)) }, ui.Snappy).Get))
		})
	})
	// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	open := b.DoubleClicked() || (on && b.Shortcut(0, ui.KeyEnter))
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	switch {
	case open && *opened < math.MaxInt:
		*selected = true
		*opened++
		b.SetChanged()
		sound.Play(sound.Open)
		kit.Log("DesktopIcon", "opened")
	case b.Clicked() && !on:
		*selected = true
		b.SetChanged()
		sound.Play(sound.Select)
		kit.Log("DesktopIcon", "selected")
	}
	return b
}
