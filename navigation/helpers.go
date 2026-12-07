// Package navigation holds bars, tabs, menus and paths.
package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mark matches one component's sliding indicator across items.
type mark struct{ id uint64 }

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// glide flies the indicator of component id between items.
func glide(id uint64) ui.ElementTransition {
	return ui.ElementTransition{Animation: &ui.Snappy, Match: mark{id}}
}

// stack puts the indicator under face, one cell.
func stack(on bool, indicator func() ui.Element, face func() ui.Element) {
	c := ui.Current()
	ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill)).Children(func() {
		if on {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("mark")
			indicator().ColumnStart(1).RowStart(1)
		}
		c.Key("face")
		face().ColumnStart(1).RowStart(1)
	})
}

// rowBase is a full-width button tinted while hovered.
func rowBase(label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius)))
	bg := s.Palette.SurfaceHover.Alpha(0)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		bg = s.Palette.SurfaceHover
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get))
}

// row is a rowBase showing label.
func row(label string) ui.Element {
	return rowBase(label).Children(func() { ui.Text(label).Style(s.SingleLine(true), s.Width(s.Fill)) })
}

// valid reports whether i indexes n items.
func valid(i, n int) bool { return i >= 0 && i < n }

// def sets an empty copy field to its English default.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// pip is a page dot that widens while on.
func pip(e ui.Element, on bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	k := e.AnimateTo("on", unit(on), ui.Snappy)
	return e.Style(s.Width(t.Space(2)+k*t.Space(4)), s.Height(t.Space(2))).Style(s.Radius(999)).Style(s.Background(t.Border.Mix(t.Accent, k)))
}

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// arrowButton is a small icon button playing cue.
func arrowButton(name, glyph string, off bool, cue sound.Cue) bool {
	c := ui.Current()
	t := c.Theme()
	b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))).Disabled(off)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get)).Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
	})
	return kit.Clicked(b, cue)
}
