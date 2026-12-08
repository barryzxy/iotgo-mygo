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

// CollapsibleNav folds a side nav to icons. The open flag lives in a signal
// mirroring the host *bool; one spring (ui.AnimateTo) drives both the column width
// and the labels' fade, so collapsing animates without a per-frame rebuild.
func CollapsibleNav(label string, list []NavItem, active *int, open *bool, o CollapsibleNavOptions) ui.Element {
	items("CollapsibleNav", label, list, active)
	if open == nil {
		panic("navigation: CollapsibleNav needs an open state")
	}
	def(&o.Collapse, "Collapse")
	def(&o.Expand, "Expand")
	t := ui.Untrack(ui.Current().Theme)
	narrow, wide := t.Space(16), t.Space(56)
	root := ui.Column().Style(s.Gap(t.Space(0.5)), s.Padding(t.Space(2)), s.Overflow(s.Clip)).FocusGroup(ui.Vertical).Label(label)
	isOpen := ptrBool(open)
	k := ui.AnimateTo(func() float32 { return unit(isOpen.Get()) }, ui.Bouncy)
	id := root.ID()
	root.Style(s.Width(func() float32 { return narrow + (wide-narrow)*k.Get() })).Children(func() {
		ui.Dynamic(func() {
			on := isOpen.Get()
			name, glyph := o.Expand, "panel-left-open"
			if on {
				name, glyph = o.Collapse, "panel-left-close"
			}
			b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(s.Fill), s.Radius(t.Radius),
				s.Background(s.Palette.SurfaceHover.Alpha(0)),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})).Expanded(on)).Key("toggle")
			b.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetRow.Pad()), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					ui.Text(name).Style(s.SingleLine(true), s.TextColor(s.Palette.TextMuted), s.Opacity(func() float32 { return k.Get() }))
				})
			})
			kit.Click(b, sound.Toggle, func() {
				isOpen.Set(!isOpen.Peek())
				kit.Log("CollapsibleNav", "toggled", "open", isOpen.Peek())
			})
		})
		navList("CollapsibleNav", id, list, active, func() float32 { return 1 - k.Get() })
	})
	return root
}
