// Package overlay holds dialogs, sheets, popovers and menus.
package overlay

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// moved reports open turning on or off.
func moved(root ui.Element, open bool, component string) (opened, closed bool) {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	was := ui.Local(root, "open", func() bool { return false })
	opened, closed = open && !*was, !open && *was
	*was = open
	if opened || closed {
		kit.Log(component, "open", open)
	}
	return opened, closed
}

// dialog shows a styled panel over a dim while open, under the name assistive
// technology reads it by. dimmed, when given, is told whether the panel went
// away under a press on the dim: the kernel folds that press and the Escape
// key into one dismissal, and a dialog holding a half-typed form tells the two
// apart - the key puts a dialog away, the click need not.
func dialog(open *bool, width float32, name string, dimmed *bool, body func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	base := ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.OnClick(func() {
			if dimmed != nil {
				*dimmed = true
			}
		})
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(backdrop.Style(s.Background(kit.Shade(0.4))), s.Transform{}, 0)
		panel.Style(s.Width(s.Fill)).Style(s.MaxWidth(width)).Style(s.Padding(theme.InsetSection.Pad())).Style(s.Radius(t.Radius * 1.5)).Style(s.Background(s.Palette.Background)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: kit.Shade(0.24)}))
		if name != "" {
			panel.Label(name)
		}
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(body)
	})
	// The dim press and the key are the dismissal no button sound covers: the
	// panel came down without choosing anything, so it says so here. A caller
	// holding dimmed judges that press itself, and sounds its own going away.
	if base.Dismissed() && dimmed == nil {
		sound.Play(sound.Close)
	}
	return base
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
		shut.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(shut.Hovered())) }, ui.Snappy).Get)).Children(func() {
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
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return tone.Mix(ink, 0.12*unit(b.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(ink)).
		Children(func() { ui.Text(label).Style(s.FontWeight(s.Bold), s.SingleLine(true)) })
}

// side runs an overlay panel with a backdrop while open.
func side(open *bool, label string, place func(back ui.Element) ui.Element, from s.Transform, body func()) (closed bool) {
	if !*open {
		return false
	}
	ui.Overlay(func() {
		back := ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).Modal()
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		kit.Arrive(back.Style(s.Background(kit.Shade(0.3))), s.Transform{}, 0)
		back.Children(func() {
			panel := place(back).Background(s.Palette.Background).Role(ui.RoleDialog).Label(label).Style(s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: kit.Shade(0.24)}))
			kit.Arrive(panel, from, 0).Children(body)
			if panel.PressedOutside() || back.OverlayShortcut(0, ui.KeyEscape) {
				*open, closed = false, true
			}
		})
	})
	return closed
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
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get)).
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
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			if it.Group != "" && (i == 0 || items[i-1].Group != it.Group) {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(it.Group).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(600), s.Padding(t.Space(1), 0, 0, 0))
			}
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(it.Label).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius)).Checked(i == on))
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			bg := s.Palette.SurfaceHover.Alpha(unit(b.Hovered()))
			if i == on {
				bg = s.Palette.Accent.Alpha(0.12)
			}
			ink := s.Palette.Text
			if it.Disabled {
				// A row that cannot run keeps its place and loses its colour: the
				// menu says what the app can do, and shows which of it is out of
				// reach right now rather than pretending the action never existed.
				bg, ink = s.Palette.Surface, s.Palette.TextMuted.Alpha(0.6)
			}
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Disabled(it.Disabled).Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Children(func() {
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

// TODO(mygo 1.0): ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
// opening focuses its bound field when open turns true.
func opening(root ui.Element, open bool) *ui.Handle {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	field := ui.Local(root, "field", func() ui.Handle { return ui.Handle{} })
	asked := ui.Local(root, "asked", func() bool { return false })
	if open && !*asked {
		// TODO(mygo 1.0): .Focus() gives the focus once and returns nothing in 1.0 (called every frame, it kept it): in a view, .AutoFocus(); from a handler, el.Focus()
		field.Focus()
	}
	*asked = open
	return field
}
