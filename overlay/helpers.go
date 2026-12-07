// Package overlay holds dialogs, sheets, popovers and menus.
package overlay

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ptrString mirrors host *string in a signal so bound widgets stay reactive.
func ptrString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("overlay: nil string state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ string) { *ptr = v })
	return sig
}

// ptrPoint mirrors host *ui.Point in a signal for draggable panels.
func ptrPoint(ptr *ui.Point) *ui.Signal[ui.Point] {
	if ptr == nil {
		panic("overlay: nil point")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ ui.Point) { *ptr = v })
	return sig
}

// ptrBool mirrors host *bool in a signal so bound widgets stay reactive.
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("overlay: nil bool state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ bool) { *ptr = v })
	return sig
}

// pullHostOpen mirrors *open into openSig on the ui clock; DrawOver misses empty roots.
func pullHostOpen(root ui.Element, open *bool, openSig *ui.Signal[bool]) {
	if open == nil || openSig == nil {
		return
	}
	c := ui.Current()
	var tick func()
	tick = func() {
		if openSig.Peek() != *open {
			openSig.Set(*open)
		}
		c.After(16*time.Millisecond, tick)
	}
	c.After(0, tick)
}

// bindOpen keeps openSig, *open, and root's OnChange aligned.
func bindOpen(root ui.Element, open *bool, openSig *ui.Signal[bool]) {
	root.Style(s.Width(s.Fill), s.Height(s.Fill))
	pullHostOpen(root, open, openSig)
}

// hostOpen mirrors a host flag the host may well flip from its own handler: the
// signal drives the widgets, and the ui-clock poll brings the host's writes
// back. A view runs once now, so without the poll an overlay would never hear
// the app decide to show it.
func hostOpen(root ui.Element, open *bool) *ui.Signal[bool] {
	if open == nil {
		panic("overlay: nil open state")
	}
	openSig := ptrBool(open)
	pullHostOpen(root, open, openSig)
	return openSig
}

// hostInt mirrors a host *int the way hostOpen mirrors a flag: the signal drives
// the widget, and the poll brings the host's own writes back in.
func hostInt(root ui.Element, count *int) *ui.Signal[int] {
	if count == nil {
		panic("overlay: nil count state")
	}
	sig := ui.NewSignal(*count)
	ui.Watch(sig.Get, func(v, _ int) { *count = v })
	c := ui.Current()
	var tick func()
	tick = func() {
		if sig.Peek() != *count {
			sig.Set(*count)
		}
		c.After(16*time.Millisecond, tick)
	}
	c.After(0, tick)
	return sig
}

// followHost watches what a view used to re-read every frame: a host
// pointer, a box's size once layout settles. It runs apply when that moves.
// Writing a signal from here is allowed, unlike in a body that runs once.
func followHost[T comparable](get func() T, apply func(v, was T)) {
	c := ui.Current()
	seen := ui.NewSignal(get())
	var tick func()
	tick = func() {
		if v := get(); v != seen.Peek() {
			seen.Set(v)
		}
		c.After(16*time.Millisecond, tick)
	}
	c.After(0, tick)
	ui.Watch(seen.Get, apply)
}

// wireHostChange notifies root when openSig transitions (user or host).
func wireHostChange(root ui.Element, openSig *ui.Signal[bool]) {
	ui.Watch(openSig.Get, func(v, was bool) {
		if v != was {
			root.SetChanged()
		}
	})
}

// wireMoved plays default open/close cues when openSig changes.
func wireMoved(openSig *ui.Signal[bool], component string) {
	ui.Watch(openSig.Get, func(v, was bool) {
		switch {
		case v && !was:
			sound.Play(sound.Open)
			kit.Log(component, "open", true)
		case was && !v:
			sound.Play(sound.Close)
			kit.Log(component, "open", false)
		}
	})
}

// moved cues each way openSig moves and logs it, the 1.0 shape of the old
// per-frame moved(root, *open, …) comparison. A nil cue stays silent: some
// overlays only ever sound their opening. The first pass counts as a move from
// closed, which is what the old ui.Local seed of false did.
func moved(openSig *ui.Signal[bool], component string, onOpen, onClose func()) {
	if openSig == nil {
		return
	}
	ui.Watch(openSig.Get, func(v, was bool) {
		switch {
		case v && !was:
			if onOpen != nil {
				onOpen()
			}
			kit.Log(component, "open", true)
		case was && !v:
			if onClose != nil {
				onClose()
			}
			kit.Log(component, "open", false)
		}
	})
}

// wireHover tracks pointer hover for animated styles.
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

// onClosed runs fn when open transitions from true to false.
func onClosed(open *ui.Signal[bool], fn func()) {
	ui.Watch(open.Get, func(v, was bool) {
		if was && !v {
			fn()
		}
	})
}

// dialog shows a styled panel over a dim while open, under the name assistive
// technology reads it by. dimmed, when given, is told whether the panel went
// away under a press on the dim: the kernel folds that press and the Escape
// key into one dismissal, and a dialog holding a half-typed form tells the two
// apart - the key puts a dialog away, the click need not.
func dialog(root ui.Element, open *bool, width float32, name string, dimmed *bool, body func()) *ui.Signal[bool] {
	c := ui.Current()
	t := c.Theme()
	openSig := ptrBool(open)
	bindOpen(root, open, openSig)
	ui.DialogBase(openSig, func(backdrop, panel ui.Element) {
		backdrop.OnClick(func() {
			if dimmed != nil {
				*dimmed = true
			}
		})
		kit.Arrive(backdrop.Style(s.Background(kit.Shade(0.4))), s.Transform{}, 0)
		panel.Style(s.Width(s.Fill)).Style(s.MaxWidth(width)).Style(s.Padding(theme.InsetSection.Pad())).Style(s.Radius(t.Radius * 1.5)).Style(s.Background(s.Palette.Background)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: kit.Shade(0.24)}))
		if name != "" {
			panel.Label(name)
		}
		kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(body)
	})
	// The kernel stays silent: every overlay picks its own cues through moved,
	// as it did when the view ran per frame.
	return openSig
}

// heading is a title row with a close button.
func heading(title, closeLabel string) (shut ui.Element) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.Grow(1), s.SingleLine(true))
		shut = kit.Press(ui.ButtonBase().Label(closeLabel).Tooltip(closeLabel).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)))
		shutHot := wireHover(shut)
		shut.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(shutHot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		})
	})
	return shut
}

// primary is a filled button in tone; its caller cues.
func primary(label string, tone, ink s.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(t.Radius)))
	bHot := wireHover(b)
	return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return tone.Mix(ink, 0.12*unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(ink)).
		Children(func() { ui.Text(label).Style(s.FontWeight(s.Bold), s.SingleLine(true)) })
}

// side runs an overlay panel with a backdrop while open.
func side(root ui.Element, open *bool, label string, place func(back ui.Element) ui.Element, from s.Transform, body func(), onDismiss func()) *ui.Signal[bool] {
	openSig := ptrBool(open)
	bindOpen(root, open, openSig)
	dismiss := func() { openSig.Set(false) }
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			back := ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).Modal()
			back.OnShortcut(0, ui.KeyEscape, dismiss)
			kit.Arrive(back.Style(s.Background(kit.Shade(0.3))), s.Transform{}, 0)
			back.Children(func() {
				panel := place(back).Style(s.Background(s.Palette.Background)).Role(ui.RoleDialog).Label(label).Style(s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: kit.Shade(0.24)}))
				panel.OnPressOutside(dismiss)
				kit.Arrive(panel, from, 0).Children(body)
			})
		})
	})
	if onDismiss != nil {
		onClosed(openSig, onDismiss)
	}
	return openSig
}

// bottom places a side panel on the window's bottom edge.
func bottom() func(back ui.Element) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return func(back ui.Element) ui.Element {
		back.Style(s.Justify(s.Center)).Style(s.Align(s.End))
		// TODO(mygo 1.0): .MaxWidth(t.Space(120)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		return ui.Column().Style(s.Width(s.Fill), s.MaxWidth(t.Space(120)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(3)), s.Radius(t.Radius*2))
	}
}

// quiet is a ghost button; its caller cues.
func quiet(label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)))
	bHot := wireHover(b)
	return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).
		Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}

// entries lists menu items; pick runs for a click.
func entries(items []MenuItem, on int, pick func(i int)) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(t.Space(60)), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Children(func() {
		for i, it := range items {
			if it.Group != "" && (i == 0 || items[i-1].Group != it.Group) {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(it.Group).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(600), s.Padding(t.Space(1), 0, 0, 0))
			}
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(it.Label).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius)).Checked(i == on)).Key(i)
			bHot := wireHover(b)
			ink := s.Palette.Text
			if it.Disabled {
				// A row that cannot run keeps its place and loses its colour: the
				// menu says what the app can do, and shows which of it is out of
				// reach right now rather than pretending the action never existed.
				ink = s.Palette.TextMuted.Alpha(0.6)
			}
			// The row's colour follows the pointer, so it is read inside the
			// binding rather than folded into a colour made once.
			bg := func() s.Color {
				switch {
				case it.Disabled:
					return s.Palette.Surface
				case i == on:
					return s.Palette.Accent.Alpha(0.12)
				default:
					return s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
				}
			}
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Disabled(it.Disabled).Style(s.Background(ui.AnimateColorTo(bg, ui.Snappy).Get)).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				n := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
				if it.Icon != "" {
					n.Children(func() {
						ui.Icon(icon.Must(it.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(ink))
					})
				}
				n.Children(func() {
					ui.Text(it.Label).Style(s.Grow(1), s.SingleLine(true), s.TextColor(ink))
					if it.Keys != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(it.Keys).Style(s.FontSize(t.Rem(0.8)))
					}
				})
			})
			b.OnClick(func() {
				pick(i)
			})
		}
	})
}

// items checks menu items and a chosen index or -1.
func items(component, label string, list []MenuItem, chosen *int) {
	if label == "" || len(list) == 0 || chosen == nil || *chosen < -1 || *chosen >= len(list) {
		panic(fmt.Sprintf("overlay: %s %q needs items and a choice or -1", component, label))
	}
	for _, it := range list {
		if it.Label == "" {
			panic(fmt.Sprintf("overlay: %s %q items need labels", component, label))
		}
		if it.Icon != "" {
			icon.Must(it.Icon)
		}
	}
}

// lighter returns the lighter of two theme colors.
func lighter(a, b s.Color) s.Color {
	if int(a.R)+int(a.G)+int(a.B) > int(b.R)+int(b.G)+int(b.B) {
		return a
	}
	return b
}

// def sets an empty copy field to its English default.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// valid reports whether i indexes n items.
func valid(i, n int) bool { return i >= 0 && i < n }

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// finite reports v is a number and not infinite.
func finite(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

// dist is the squared distance between two points.
func dist(a, b ui.Point) float32 {
	return (a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y)
}

// toned is a feedback tone's color and Lucide icon.
func toned(t *ui.Theme, tone feedback.Tone) (s.Color, string) {
	switch tone {
	case feedback.ToneInfo:
		return t.Accent, "info"
	case feedback.ToneSuccess:
		return t.Success, "circle-check"
	case feedback.ToneWarning:
		return t.Warning, "triangle-alert"
	case feedback.ToneDanger:
		return t.Danger, "circle-x"
	}
	panic("overlay: unknown tone")
}

// wireOpenFocus focuses field once each time open becomes true.
func wireOpenFocus(open *ui.Signal[bool], field interface{ Focus(...ui.FocusOptions) }) {
	asked := ui.NewSignal(false)
	ui.Watch(open.Get, func(v, _ bool) {
		if v && !asked.Peek() {
			field.Focus()
		}
		asked.Set(v)
	})
}
