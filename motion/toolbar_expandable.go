package motion

import (
	"github.com/barryzxy/iotgo-mygo/theme"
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
func ToolbarExpandable(c *ui.Context, items []ToolbarItem, activeIndex *int, o ToolbarExpandableOptions) ui.Element {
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

	shell := ui.Column(c).Width(o.Width).Radius(float32(t.Radius)).
		Background(t.Surface).Border(1, t.Border).Clip()
	if t.Dark {
		shell.Shadow(0, 2, 10, -2, ui.RGB(0, 0, 0).Alpha(0.40))
	} else {
		shell.Shadow(0, 2, 10, -2, ui.RGB(9, 9, 11).Alpha(0.07))
	}

	target := float32(0)
	if isOpen {
		target = o.PanelHeight
	}
	drawerH := target
	if !still(c) {
		drawerH = clamp32(shell.Spring("crychic.tooldrawer", target, ui.SpringOptions{
			Stiffness: orFloat(o.Stiffness, 320),
			Damping:   orFloat(o.Damping, 28),
			Mass:      orFloat(o.Mass, 0.7),
		}), 0, o.PanelHeight*1.2)
	}
	drawerOp := clamp32(drawerH/maxF(o.PanelHeight, 1), 0, 1)

	shell.Children(func() {
		if drawerH > 1 {
			ui.Box(c).Key("drawer").WidthPercent(100).Height(drawerH).Clip().
				BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Opacity(drawerOp).
				Children(func() {
					if isOpen && items[active].Content != nil {
						ui.Column(c).WidthPercent(100).Padding(12, 14).Gap(t.Space(1)).
							Children(items[active].Content)
					}
				})
		}
		ui.Row(c).Key("bar").WidthPercent(100).Padding(6).
			Justify(ui.SpaceAround).AlignItems(ui.Center).Children(func() {
			for i, item := range items {
				toolbarBtn(c, t, i, item, active, activeIndex)
			}
		})
	})
	return shell
}

// toolbarBtn draws one icon button and flips the host selection when tapped.
func toolbarBtn(c *ui.Context, t *ui.Theme, idx int, item ToolbarItem, active int, activeIndex *int) {
	sel := idx == active
	name := item.Label
	if name == "" {
		name = item.Glyph
	}
	btn := ui.Box(c).Key(idx).Size(38, 34).Radius(float32(t.Radius) * 0.6).
		Center().Cursor(ui.CursorPointer).Label(name).Tooltip(item.Label)
	fg := t.TextMuted
	switch {
	case sel:
		btn.Background(t.SurfaceHover)
		fg = t.Text
	case btn.Hovered():
		btn.Background(t.SurfacePressed)
		fg = t.Text
	}
	btn.Children(func() {
		if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(theme.IconSizePx, theme.IconSizePx).TextColor(fg)
		} else {
			ui.Text(c, item.Glyph).FontSize(13).FontWeight(600).TextColor(fg).SingleLine()
		}
	})
	if btn.Clicked() && activeIndex != nil {
		if *activeIndex == idx {
			*activeIndex = -1
		} else {
			*activeIndex = idx
		}
	}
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
