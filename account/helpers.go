// Package account holds account and billing components.
package account

import (
	"fmt"
	"math"
	"net/mail"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func validEmail(s string) bool {
	_, err := mail.ParseAddress(s)
	return err == nil
}

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Shadow(style.Palette.Text.Alpha(0.06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.
		Text.Alpha(0.06)}))
	return kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
}

// tile is a tinted round icon square.
func tile(mark string, ink style.Color, size float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink))
	return box.Children(func() { glyph(mark, size*0.5) })
}

// head is a form header: icon tile, title, optional subtitle.
func head(mark, title, sub string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
		kit.Arrive(tile(mark, style.Palette.Accent, t.Space(10)), style.Transform{Scale: 0.6}, 0)
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(title).Style(style.FontSize(t.Rem(1.05)), style.FontWeight(style.Bold), style.Width(style.Fill))
			if sub != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(sub).Style(style.FontSize(t.Rem(0.8)), style.Wrap(true), style.Width(style.Fill))
			}
		})
	})
}

// wireHover tracks pointer hover for animated styles.
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

// listGen drives ui.DynamicOn so mutable slices can rebuild rows.
func listGen() *ui.Signal[int] { return ui.NewSignal(0) }

func bumpList(gen *ui.Signal[int]) { gen.Set(gen.Get() + 1) }

// onFrame calls fn when read() changes each frame (external app state).
func onFrame[T comparable](read func() T, fn func(v, was T)) {
	var last T
	ui.OnFrame(func(ui.Frame) bool {
		v := read()
		if v == last {
			return false
		}
		was := last
		last = v
		fn(v, was)
		return true
	})
}

// fieldSignal is field bound to a string signal.
func fieldSignal(caption, mark string, text *ui.Signal[string], password bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	var in ui.Element
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Columns(style.Repeat(1, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(1))).Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		frame := ui.Row().Style(style.RowStart(2), style.ColumnStart(1), style.Width(style.Fill), style.MinWidth(0), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.
			Background))
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		frame.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
		frame.Children(func() {
			glyph(mark, 16).Style(style.TextColor(style.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			box := ui.TextInputBase(text).Placeholder(caption)
			if password {
				box = box.Password(true)
			}
			in = box.Label(caption).Style(style.FontSize(t.Rem(0.88)), style.Grow(1), style.MinWidth(0))
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(caption).Style(style.RowStart(1), style.ColumnStart(1), style.FontSize(t.Rem(0.78)), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
	})
	return in
}

// field is a framed input built before its caption.
func field(caption, mark string, value *string, password bool) ui.Element {
	text := ui.NewSignal(*value)
	onFrame(func() string { return *value }, func(v, _ string) {
		if text.Get() != v {
			text.Set(v)
		}
	})
	in := fieldSignal(caption, mark, text, password)
	in.OnChange(func() { *value = text.Get() })
	return in
}

// primary is the accent action with an optional icon.
func primary(label, mark string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(2), t.Space(3.5)), style.Radius(t.Radius)))
	hot := wireHover(b)
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.AccentHover, unit(hot.Get())) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText))
	return b.Children(func() { content(label, mark) })
}

// outline is the bordered secondary action.
func outline(label, text, mark string, ink style.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.NoShrink(true)))
	hot := wireHover(b)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(ink.Alpha(0.1), unit(hot.Get())) }, ui.Snappy).Get))
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(ink, unit(hot.Get())*0.6) }, ui.Snappy).Get)).Style(style.TextColor(ink))
	return b.Children(func() { content(text, mark) })
}

func content(text, mark string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
		if mark != "" {
			glyph(mark, 16)
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.NoShrink(true))
	})
}

// note is a tinted status line that pops in.
func note(mark, text string, ink style.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(ink.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(2), t.Space(2.5)), style.Radius(t.Radius), style.Background(ink.Alpha(0.1)), style.TextColor(ink))
	return kit.Arrive(row, style.Transform{Y: -t.Space(1)}, 0).Children(func() {
		glyph(mark, 16)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(style.FontSize(t.Rem(0.82)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0))
	})
}

// empty is a centered empty-list state.
func empty(mark, text string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(6), t.Space(3)))
	kit.Arrive(col, style.Transform{Scale: 0.9}, 0).Children(func() {
		kit.Arrive(tile(mark, style.Palette.TextMuted, t.Space(10)), style.Transform{Scale: 0.5}, 120*time.Millisecond)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(text).Style(style.FontSize(t.Rem(0.85)))
	})
}

// meter is a bar filled to share in ink.
func meter(share float32, ink style.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Background(style.Palette.SurfaceHover))
	grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	w := grow.Get() * ui.AnimateTo(func() float32 { return max(0, min(1, share)) }, ui.Smooth).Get()
	col := ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get()
	return bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * w, H: r.H}, col, 999)
	}))
}

// dot joins two meta texts with a drawn dot.
func dot() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(style.Palette.TextMuted.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Width(t.Space(0.75)), style.Height(t.Space(0.75))).Style(style.NoShrink(true), style.Radius(999), style.Background(style.Palette.TextMuted.Alpha(0.6)))
}

// track is a switch drawing with a sliding knob.
func track(on, hover bool) {
	c := ui.Current()
	t := c.Theme()
	b := ui.Box().Style(style.Width(t.Space(9)), style.Height(t.Space(5))).Style(style.NoShrink(true), style.Radius(999))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.SurfaceHover.Mix(t.Border, 0.6*unit(hover)).Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
	x := ui.AnimateTo(func() float32 { return unit(on) }, ui.Snappy).Get()
	pad := t.Space(0.5)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		d := r.H - 2*pad
		p.Fill(ui.Rect{X: r.X + pad + x*(r.W-r.H), Y: r.Y + pad, W: d, H: d}, style.Palette.Background, d/2)
	})
}

// tick is a checkbox square whose check pops in.
func tick(on, hover bool) {
	c := ui.Current()
	t := c.Theme()
	box := ui.Box().Style(style.Width(t.Space(5)), style.Height(t.Space(5))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius*0.6))
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	box.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.Accent, unit(on)) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText))
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	box.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, max(unit(on), unit(hover))) }, ui.Snappy).Get))
	box.Children(func() {
		if on {
			kit.Arrive(glyph("check", 14), style.Transform{Scale: 0.3}, 0).Key("check")
		}
	})
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("account: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
// rowExit fades a removed row out.
var rowExit = style.Of(
	style.Exit(style.Opacity(0)),
	ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}, Opacity: true}),
)
