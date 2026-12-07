package motion

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToolbarItem is one icon tab in ToolbarExpandable.
type ToolbarItem struct {
	// ID names the item for hosts that track selection by key.
	ID string
	// Label is the hover tooltip and accessible name.
	Label string
	// Icon is an optional glyph SVG; Glyph is used when it is nil.
	Icon *ui.SVG
	// Glyph is a single fallback character drawn when Icon is nil.
	Glyph string
	// Content fills the drawer panel while this item is active.
	Content func()
}

// ToolbarExpandableOptions tunes the shell and its drawer.
type ToolbarExpandableOptions struct {
	// Width is the toolbar shell width in DIPs; zero uses 280.
	Width float32
	// PanelHeight is the drawer's open height; zero uses 112.
	PanelHeight float32
	// Stiffness, Damping, Mass tune the drawer spring.
	Stiffness float64
	Damping   float64
	Mass      float64
}

// ToolbarExpandable draws a monochrome icon bar whose drawer panel expands
// above it, holding the active item's content, then collapses on re-tap.
//
// activeIndex is owned by the host: -1 keeps the drawer shut, a valid index
// opens it. The drawer height rides a spring so opening stays smooth, and a
// reduce-motion host snaps to the open or closed height instead.
func ToolbarExpandable(items []ToolbarItem, activeIndex *int, o ToolbarExpandableOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	if o.Width <= 0 {
		o.Width = 280
	}
	if o.PanelHeight <= 0 {
		o.PanelHeight = 112
	}
	active := -1
	if activeIndex != nil {
		active = *activeIndex
	}
	isOpen := active >= 0 && active < len(items)

	// TODO(mygo 1.0): .Width(o.Width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	shell := ui.Column().Style(s.Width(o.Width), s.Radius(float32(t.Radius)), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Overflow(s.Clip))
	if t.Dark {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
		shell.Style(s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 10, Spread: -2, Color: s.RGB(0, 0, 0).Alpha(0.40)}))
	} else {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
		shell.Style(s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 10, Spread: -2, Color: s.RGB(9, 9, 11).Alpha(0.07)}))
	}

	target := float32(0)
	if isOpen {
		target = o.PanelHeight
	}
	drawerH := target
	if !still() {
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.Spring) or animate the element's style with ui.Animate(…)
		drawerH = clamp32(shell.Spring("crychic.tooldrawer", target, ui.SpringOptions{
			Stiffness: orFloat(o.Stiffness, 320),
			Damping:   orFloat(o.Damping, 28),
			Mass:      orFloat(o.Mass, 0.7),
		}), 0, o.PanelHeight*1.2)
	}
	drawerOp := clamp32(drawerH/maxF(o.PanelHeight, 1), 0, 1)

	shell.Children(func() {
		if drawerH > 1 {
			// TODO(mygo 1.0): .Opacity(drawerOp) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Key("drawer").Style(s.Width(s.Percent(100)), s.Height(drawerH), s.Overflow(s.Clip), s.BorderColor(s.Palette.
				Border), s.Opacity(drawerOp), s.BorderWidth(0, 0, 1, 0)).
				Children(func() {
					if isOpen && items[active].Content != nil {
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Width(s.Percent(100)), s.Padding(12, 14), s.Gap(t.Space(1))).
							Children(items[active].Content)
					}
				})
		}
		ui.Row().Key("bar").Style(s.Width(s.Percent(100)), s.Padding(6), s.Justify(s.SpaceAround), s.Align(s.Center)).Children(func() {
			for i, item := range items {
				toolbarBtn(t, i, item, active, activeIndex)
			}
		})
	})
	return shell
}

// toolbarBtn draws one icon button and flips the host selection when tapped.
func toolbarBtn(t *ui.Theme, idx int, item ToolbarItem, active int, activeIndex *int) {
	sel := idx == active
	name := item.Label
	if name == "" {
		name = item.Glyph
	}
	// TODO(mygo 1.0): .Radius(float32(t.Radius) * 0.6) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	btn := ui.Box().Key(idx).Style(s.Width(38), s.Height(34)).Style(s.Radius(float32(t.Radius)*0.6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Label(name).Tooltip(item.Label)
	fg := t.TextMuted
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case sel:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		btn.Style(s.Background(t.SurfaceHover))
		fg = t.Text
	case btn.Hovered():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		btn.Style(s.Background(t.SurfacePressed))
		fg = t.Text
	}
	btn.Children(func() {
		if item.Icon != nil {
			// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(item.Icon).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(fg))
		} else {
			// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(item.Glyph).Style(s.FontSize(13), s.FontWeight(600), s.TextColor(fg), s.SingleLine(true))
		}
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	btn.OnClick(func() {
		if activeIndex != nil {
			if *activeIndex == idx {
				*activeIndex = -1
			} else {
				*activeIndex = idx
			}
		}
	})
}

// clamp32 keeps v within lo..hi.
func clamp32(v, lo, hi float32) float32 {
	return min(max(v, lo), hi)
}

// orFloat returns v unless it is zero, then the fallback.
func orFloat(v, fallback float64) float64 {
	if v == 0 {
		return fallback
	}
	return v
}

// maxF is the float64 max used by the drawer's opacity guard.
func maxF(a, b float32) float32 {
	return max(a, b)
}
