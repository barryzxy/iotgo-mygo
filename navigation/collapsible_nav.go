package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CollapsibleNavOptions tune a CollapsibleNav.
type CollapsibleNavOptions struct {
	// Collapse and Expand name the toggle button.
	Collapse, Expand string
}

// CollapsibleNav folds a side nav to icons.
func CollapsibleNav(label string, list []NavItem, active *int, open *bool, o CollapsibleNavOptions) ui.Element {
	c := ui.Current()
	items("CollapsibleNav", label, list, active)
	if open == nil {
		panic("navigation: CollapsibleNav needs an open state")
	}
	def(&o.Collapse, "Collapse")
	def(&o.Expand, "Expand")
	t := c.Theme()
	narrow, wide := t.Space(16), t.Space(56)
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(0.5)), s.Padding(t.Space(2)), s.Overflow(s.Clip)).FocusGroup(ui.Vertical).Label(label)
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	k := root.AnimateTo("open", unit(*open), ui.Bouncy)
	id := root.ID()
	// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
	root.Style(s.Width(narrow + (wide-narrow)*k)).Children(func() {
		name, glyph := o.Collapse, "panel-left-close"
		if !*open {
			name, glyph = o.Expand, "panel-left-open"
		}
		b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(s.Fill), s.Radius(t.Radius))).Expanded(*open)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetRow.Pad()), s.Align(s.Center)).Children(func() {
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
				// TODO(mygo 1.0): .Opacity(k) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.SingleLine(true), s.TextColor(s.Palette.TextMuted), s.Opacity(k))
			})
		})
		kit.Click(b, sound.Toggle, func() {
			*open = !*open
			root.SetChanged()
			kit.Log("CollapsibleNav", "toggled", "open", *open)
		})
		if navList("CollapsibleNav", id, list, active, 1-k) {
			root.SetChanged()
		}
	})
	return root
}
