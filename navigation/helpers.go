// Package navigation holds bars, tabs, menus and paths.
package navigation

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mark matches one component's sliding indicator across items.
type mark struct{ id uint64 }

// glide flies the indicator of component id between items. In 1.0 a transition
// is a style attribute, so this returns one to chain with .Style, naming Position
// and Size (the marker slides and resizes between cells) plus the shared Match id.
func glide(id uint64) s.Attr {
	return ui.Animate(&ui.Transition{Position: true, Size: true, Animation: ui.Snappy, Match: mark{id}})
}

// stack puts the indicator under face, one cell. Keys ride the elements now that
// c.Key is gone, and grid placement is a style attribute rather than a method.
func stack(on bool, indicator func() ui.Element, face func() ui.Element) {
	ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill)).Children(func() {
		if on {
			indicator().Style(s.ColumnStart(1), s.RowStart(1)).Key("mark")
		}
		face().Style(s.ColumnStart(1), s.RowStart(1)).Key("face")
	})
}

// rowBase is a full-width button tinted while hovered. Hover is a style attribute
// now (s.Hover), animated by a color transition, instead of polling Hovered() each
// frame — the view only runs once.
func rowBase(label string) ui.Element {
	t := ui.Untrack(ui.Current().Theme)
	return kit.Press(ui.ButtonBase().Label(label).Style(
		s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius),
		s.Background(s.Palette.SurfaceHover.Alpha(0)),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}),
	))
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

// pip is a page dot that widens while on. on is a binding so the
// dot follows the
// current page after the view runs its single pass; the width and color animate
// off one spring (ui.AnimateTo), read through func bindings.
func pip(e ui.Element, on func() bool) ui.Element {
	t := ui.Untrack(ui.Current().Theme)
	k := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	return e.Style(
		s.Width(func() float32 { return t.Space(2) + k.Get()*t.Space(4) }),
		s.Height(t.Space(2)), s.Radius(999),
		s.Background(func() s.Color { return t.Border.Mix(t.Accent, k.Get()) }),
	)
}

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// arrowButton is a small icon button playing cue; onClick runs when it is pressed.
// It no longer returns whether it was clicked (immediate mode ran per frame): the
// action moves into onClick, and off is a binding so the disabled look follows the
// page. Hover darkens via s.Hover instead of polling Hovered().
func arrowButton(name, glyph string, off func() bool, cue sound.Cue, onClick func()) {
	t := ui.Untrack(ui.Current().Theme)
	b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})))
	if off != nil {
		b = b.Disabled(off)
	}
	kit.Click(b, cue, onClick)
	b.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
	})
}

// ptrBool mirrors host *bool in a signal so bound widgets stay reactive; changes
// flow signal -> pointer (ui.Watch). The navigation views run once, so state that
// a widget mutates must live in a signal, not a bare pointer.
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("navigation: nil bool state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ bool) { *ptr = v })
	return sig
}

// ptrInt mirrors host *int in a signal.
func ptrInt(ptr *int) *ui.Signal[int] {
	if ptr == nil {
		panic("navigation: nil int state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ int) { *ptr = v })
	return sig
}

// ptrFloat mirrors host *float64 in a signal.
func ptrFloat(ptr *float64) *ui.Signal[float64] {
	if ptr == nil {
		panic("navigation: nil float64 state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ float64) { *ptr = v })
	return sig
}

// ptrString mirrors host *string in a signal.
func ptrString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("navigation: nil string state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ string) { *ptr = v })
	return sig
}

// ptrBoolSlice mirrors host *[]bool in a signal. Callers clone before flipping a
// flag so Set sees a distinct value, per the 1.0 signal rules.
func ptrBoolSlice(ptr *[]bool) *ui.Signal[[]bool] {
	if ptr == nil {
		panic("navigation: nil []bool state")
	}
	sig := ui.NewSignalFunc(slices.Clone(*ptr), slices.Equal[[]bool])
	ui.WatchFunc(sig.Get, func(v, _ []bool) { *ptr = v }, slices.Equal[[]bool])
	return sig
}

// ptrStringSlice mirrors host *[]string in a signal, for trails and stacks. Clone
// the slice before Set so the equal check sees a distinct value.
func ptrStringSlice(ptr *[]string) *ui.Signal[[]string] {
	if ptr == nil {
		panic("navigation: nil []string state")
	}
	sig := ui.NewSignalFunc(slices.Clone(*ptr), slices.Equal[[]string])
	ui.WatchFunc(sig.Get, func(v, _ []string) { *ptr = v }, slices.Equal[[]string])
	return sig
}

// wireHover tracks pointer hover for animated styles that go beyond a color.
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}
