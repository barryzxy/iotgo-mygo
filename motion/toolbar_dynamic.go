package motion

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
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
func ToolbarDynamic(query *string, o ToolbarDynamicOptions) ui.Element {
	c := ui.Current()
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
	pill := ui.Box().Style(s.Radius(float32(t.Radius)), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Overflow(s.Clip))
	if t.Dark {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
		pill.Style(s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 10, Spread: -2, Color: s.RGB(0, 0, 0).Alpha(0.40)}))
	} else {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
		pill.Style(s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 10, Spread: -2, Color: s.RGB(9, 9, 11).Alpha(0.07)}))
	}

	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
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
	if !still() {
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.Spring) or animate the element's style with ui.Animate(…)
		curW = pill.Spring("crychic.tdynw", target, ui.SpringOptions{
			Stiffness: orFloat(o.Stiffness, 340),
			Damping:   orFloat(o.Damping, 28),
			Mass:      orFloat(o.Mass, 0.7),
		})
	}
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
	pill.Style(s.Width(curW)).Style(s.Padding(6))

	pill.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if !isOpen {
			ui.Row().Key("closed").Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				pillIcon(t, "user", o.UserIcon, "U", nil)
				pillIcon(t, "search", o.SearchIcon, "S", func() { setOpen(true) })
			})
			return
		}
		ui.Row().Key("open").Style(s.Width(s.Percent(100)), s.Align(s.Center), s.Gap(6)).Children(func() {
			pillIcon(t, "back", o.BackIcon, "←", func() { setOpen(false) })
			q := query
			if q == nil {
				dummy := ""
				q = &dummy
			}
			inp := ui.TextInput(q).
				Placeholder(o.Placeholder).Style(s.Grow(1), s.MinWidth(0), s.Height(34), s.Padding(0, 10), s.Radius(float32(t.Radius)*0.6), s.Background(s.Palette.
				Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.FontSize(12.5), s.TextColor(s.Palette.
				Text), s.PlaceholderColor(s.Palette.
				TextMuted))
			// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
			if inp.Shortcut(0, ui.KeyEscape) {
				setOpen(false)
			}
		})
	})
	return pill
}

// pillIcon draws one icon button in the pill and runs onClick when tapped.
func pillIcon(t *ui.Theme, key string, icon *ui.SVG, fallback string, onClick func()) {
	// TODO(mygo 1.0): .Radius(float32(t.Radius) * 0.6) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.Box().Key(key).Style(s.Width(34), s.Height(34)).Style(s.NoShrink(true), s.Radius(float32(t.Radius)*0.6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Label(key)
	fg := t.TextMuted
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Background(t.SurfaceHover))
		fg = t.Text
	}
	b.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if icon != nil {
			// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(icon).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(fg))
		} else {
			// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(fallback).Style(s.FontSize(14), s.FontWeight(600), s.TextColor(fg), s.SingleLine(true))
		}
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	b.OnClick(func() {
		if onClick != nil {
			onClick()
		}
	})
}
