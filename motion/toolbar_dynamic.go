package motion

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// ToolbarDynamicOptions tunes the pill and its search bar.
type ToolbarDynamicOptions struct {
	// Placeholder is the search field hint text.
	Placeholder string
	// CompactWidth is the collapsed pill width; zero uses 94.
	CompactWidth float32
	// ExpandedWidth is the open search bar width; zero uses 272.
	ExpandedWidth float32
	// Open lets a host drive the expanded state; nil keeps it internal.
	Open *bool
	// UserIcon, SearchIcon, BackIcon override the fallback glyphs.
	UserIcon   *ui.SVG
	SearchIcon *ui.SVG
	BackIcon   *ui.SVG
	// Stiffness, Damping, Mass tune the width spring.
	Stiffness float64
	Damping   float64
	Mass      float64
}

// dynToolbar holds the pill's internal open latch when no host owns it.
type dynToolbar struct {
	open bool
}

// ToolbarDynamic is a compact pill that springs wider into a live search bar
// when its search glyph is tapped, and back on Escape or the back glyph.
//
// The query pointer is optional: a nil host still gets a working, typing
// field, it just does not read the text back. Width rides a spring so the
// morph is smooth; a reduce-motion host snaps between the two widths.
func ToolbarDynamic(c *ui.Context, query *string, o ToolbarDynamicOptions) ui.Element {
	t := c.Theme()
	if o.Placeholder == "" {
		o.Placeholder = "Search"
	}
	if o.CompactWidth <= 0 {
		o.CompactWidth = 94
	}
	if o.ExpandedWidth <= 0 {
		o.ExpandedWidth = 272
	}
	pill := ui.Box(c).Radius(float32(t.Radius)).Background(t.Surface).
		Border(1, t.Border).Clip()
	if t.Dark {
		pill.Shadow(0, 2, 10, -2, ui.RGB(0, 0, 0).Alpha(0.40))
	} else {
		pill.Shadow(0, 2, 10, -2, ui.RGB(9, 9, 11).Alpha(0.07))
	}

	local := ui.Local(pill, "crychic.tdyn", func() dynToolbar { return dynToolbar{} })
	isOpen := local.open
	if o.Open != nil {
		isOpen = *o.Open
	}
	// One latch for every path, so the bar chimes only when it really changes
	// width: the glyph, the back glyph and Escape all sound the same way.
	setOpen := func(v bool) {
		if v != isOpen {
			if v {
				sound.Play(sound.Open)
			} else {
				sound.Play(sound.Close)
			}
		}
		local.open = v
		if o.Open != nil {
			*o.Open = v
		}
	}

	target := o.CompactWidth
	if isOpen {
		target = o.ExpandedWidth
	}
	curW := target
	if !still(c) {
		curW = pill.Spring("crychic.tdynw", target, ui.SpringOptions{
			Stiffness: orFloat(o.Stiffness, 340),
			Damping:   orFloat(o.Damping, 28),
			Mass:      orFloat(o.Mass, 0.7),
		})
	}
	pill.Width(curW).Padding(6)

	pill.Children(func() {
		if !isOpen {
			ui.Row(c.Key("closed")).AlignItems(ui.Center).Gap(6).Children(func() {
				pillIcon(c, t, "user", o.UserIcon, "U", nil)
				pillIcon(c, t, "search", o.SearchIcon, "S", func() { setOpen(true) })
			})
			return
		}
		ui.Row(c.Key("open")).WidthPercent(100).AlignItems(ui.Center).Gap(6).Children(func() {
			pillIcon(c, t, "back", o.BackIcon, "←", func() { setOpen(false) })
			q := query
			if q == nil {
				dummy := ""
				q = &dummy
			}
			inp := ui.TextInput(c, q).Grow(1).MinWidth(0).Height(34).
				Padding(0, 10).Radius(float32(t.Radius)*0.6).Background(t.Surface).
				Border(1, t.Border).FontSize(12.5).TextColor(t.Text).
				Placeholder(o.Placeholder).PlaceholderColor(t.TextMuted)
			if inp.Shortcut(0, ui.KeyEscape) {
				setOpen(false)
			}
		})
	})
	return pill
}

// pillIcon draws one icon button in the pill and runs onClick when tapped.
func pillIcon(c *ui.Context, t *ui.Theme, key string, icon *ui.SVG, fallback string, onClick func()) {
	b := ui.Box(c.Key(key)).Size(34, 34).Shrink(0).Radius(float32(t.Radius) * 0.6).
		Center().Cursor(ui.CursorPointer).Label(key)
	fg := t.TextMuted
	if b.Hovered() {
		b.Background(t.SurfaceHover)
		fg = t.Text
	}
	b.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(theme.IconSizePx, theme.IconSizePx).TextColor(fg)
		} else {
			ui.Text(c, fallback).FontSize(14).FontWeight(600).TextColor(fg).SingleLine()
		}
	})
	if b.Clicked() && onClick != nil {
		onClick()
	}
}
