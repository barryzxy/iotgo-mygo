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
	"github.com/egoist/mygo/ui"
)

// moved reports open turning on or off.
func moved(root ui.Element, open bool, component string) (opened, closed bool) {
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
func dialog(c *ui.Context, open *bool, width float32, name string, dimmed *bool, body func()) ui.Element {
	t := c.Theme()
	base := ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		if dimmed != nil && backdrop.Clicked() {
			*dimmed = true
		}
		kit.Arrive(backdrop.Background(kit.Shade(0.4)), ui.Pose{Fade: 1}, 0)
		panel.FillWidth().MaxWidth(width).Padding(theme.InsetSection.Pad(c)).Radius(t.Radius*1.5).Background(t.Background).Shadow(0, 12, 32, 0, kit.Shade(0.24))
		if name != "" {
			panel.Label(name)
		}
		kit.Arrive(panel, ui.Pose{Scale: 0.95, Fade: 1}, 0)
		ui.Column(c).FillWidth().Gap(t.Space(3)).Children(body)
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
func heading(c *ui.Context, title, closeLabel string) (shut ui.Element) {
	t := c.Theme()
	ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
		ui.Text(c, title).Bold().FontSize(t.Rem(1.1)).Grow(1).SingleLine()
		shut = kit.Press(ui.ButtonBase(c).Label(closeLabel).Tooltip(closeLabel).Size(t.Space(8), t.Space(8)).Center().Radius(t.Radius))
		shut.Background(shut.AnimateColor("bg", t.SurfaceHover.Alpha(unit(shut.Hovered())), ui.Snappy)).Children(func() {
			ui.Icon(c, icon.Must("x")).Size(theme.IconSizePx, theme.IconSizePx)
		})
	})
	return shut
}

// primary is a filled button in tone; its caller cues.
func primary(c *ui.Context, label string, tone, ink ui.Color) ui.Element {
	t := c.Theme()
	b := kit.Press(ui.ButtonBase(c).Label(label).Padding(t.Space(2), t.Space(4)).Radius(t.Radius))
	return b.Background(b.AnimateColor("bg", tone.Mix(ink, 0.12*unit(b.Hovered())), ui.Snappy)).TextColor(ink).
		Children(func() { ui.Text(c, label).Bold().SingleLine() })
}

// side runs an overlay panel with a backdrop while open.
func side(c *ui.Context, open *bool, label string, place func(back ui.Element) ui.Element, from ui.Pose, body func()) (closed bool) {
	if !*open {
		return false
	}
	ui.Overlay(c, func() {
		back := ui.Row(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Modal()
		kit.Arrive(back.Background(kit.Shade(0.3)), ui.Pose{Fade: 1}, 0)
		back.Children(func() {
			panel := place(back).Background(c.Theme().Background).Role(ui.RoleDialog).Label(label).Shadow(0, 12, 32, 0, kit.Shade(0.24))
			kit.Arrive(panel, from, 0).Children(body)
			if panel.PressedOutside() || back.OverlayShortcut(0, ui.KeyEscape) {
				*open, closed = false, true
			}
		})
	})
	return closed
}

// bottom places a side panel on the window's bottom edge.
func bottom(c *ui.Context) func(back ui.Element) ui.Element {
	t := c.Theme()
	return func(back ui.Element) ui.Element {
		back.Justify(ui.Center).AlignItems(ui.End)
		return ui.Column(c).FillWidth().MaxWidth(t.Space(120)).Padding(theme.InsetCard.Pad(c)).Gap(t.Space(3)).Radius(t.Radius * 2)
	}
}

// quiet is a ghost button; its caller cues.
func quiet(c *ui.Context, label string) ui.Element {
	t := c.Theme()
	b := kit.Press(ui.ButtonBase(c).Label(label).Padding(t.Space(2), t.Space(3)).Radius(t.Radius))
	return b.Background(b.AnimateColor("bg", t.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)).
		Children(func() { ui.Text(c, label).SingleLine() })
}

// entries lists menu items; pick runs for a click.
func entries(c *ui.Context, items []MenuItem, on int, pick func(i int)) {
	t := c.Theme()
	ui.Column(c).Width(t.Space(60)).Gap(t.Space(0.5)).FocusGroup(ui.Vertical).Children(func() {
		for i, it := range items {
			c.Key(i)
			if it.Group != "" && (i == 0 || items[i-1].Group != it.Group) {
				kit.Muted(c, it.Group).FontSize(t.Rem(0.75)).FontWeight(600).Padding(t.Space(1), 0, 0, 0)
			}
			b := kit.Press(ui.ButtonBase(c).Label(it.Label).FillWidth().Padding(t.Space(1.5), t.Space(2.5)).Radius(t.Radius).Checked(i == on))
			bg := t.SurfaceHover.Alpha(unit(b.Hovered()))
			if i == on {
				bg = t.Accent.Alpha(0.12)
			}
			ink := t.Text
			if it.Disabled {
				// A row that cannot run keeps its place and loses its colour: the
				// menu says what the app can do, and shows which of it is out of
				// reach right now rather than pretending the action never existed.
				bg, ink = t.Surface, t.TextMuted.Alpha(0.6)
			}
			b.Disabled(it.Disabled).
				Background(b.AnimateColor("bg", bg, ui.Snappy)).Children(func() {
				n := ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Center)
				if it.Icon != "" {
					n.Children(func() {
						ui.Icon(c, icon.Must(it.Icon)).Size(theme.IconSizePx, theme.IconSizePx).TextColor(ink)
					})
				}
				n.Children(func() {
					ui.Text(c, it.Label).Grow(1).SingleLine().TextColor(ink)
					if it.Keys != "" {
						kit.Muted(c, it.Keys).FontSize(t.Rem(0.8))
					}
				})
			})
			if b.Clicked() {
				pick(i)
			}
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
func lighter(a, b ui.Color) ui.Color {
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
func toned(t *ui.Theme, tone feedback.Tone) (ui.Color, string) {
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

// opening focuses its bound field when open turns true.
func opening(c *ui.Context, root ui.Element, open bool) *ui.Handle {
	field := ui.Local(root, "field", func() ui.Handle { return ui.Handle{} })
	asked := ui.Local(root, "asked", func() bool { return false })
	if open && !*asked {
		field.Focus(c)
	}
	*asked = open
	return field
}
