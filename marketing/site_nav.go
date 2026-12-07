package marketing

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SiteNavOptions word the bar; Menu labels the narrow menu button.
type SiteNavOptions struct{ Menu string }

// SiteNav folds its links into a menu; cue Open.
func SiteNav(brand string, links []string, active *string, act string, o SiteNavOptions) (root, button ui.Element) {
	c := ui.Current()
	if strings.TrimSpace(brand) == "" || strings.TrimSpace(act) == "" || len(links) == 0 || active == nil || *active != "" && !slices.Contains(links, *active) {
		panic(fmt.Sprintf("marketing: SiteNav %q needs links, an action and an active link among them", brand))
	}
	unique("SiteNav", links)
	def(&o.Menu, "Menu")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(t.Space(2.5), t.Space(4)), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border), style.Background(style.Palette.
		Background)).Role(ui.RoleToolbar)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, style.Transform{Y: -t.Space(2)}, 0)
	w := root.LayoutBounds().W
	kit.Settle(root, []float32{w}, func() []float32 { return []float32{root.LayoutBounds().W} })
	bold := func(s string, size float32) float32 {
		// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
		tw, _ := c.MeasureText(0, ui.Span{Text: s, Style: style.Of(style.FontSize(size), style.FontWeight(700))})
		return tw
	}
	need := float32(len(links)-1) * t.Space(1)
	for _, l := range links {
		need += bold(l, t.Rem(0.82)) + 2*t.Space(2)
	}
	brandW := t.Space(10) + min(bold(brand, t.Rem(0.95)), t.Space(40))
	actW := min(bold(act, t.Rem(0.84)), t.Space(60)) + 2*t.Space(4)
	// Room left for links beside brand, action, padding and gaps.
	room := w - 2*t.Space(4) - 2 - brandW - actW - 2*t.Space(3)
	compact := w > 0 && room < need
	// Compact: brand and action share what Menu leaves.
	brandCap, actCap := t.Space(40), t.Space(60)
	if compact {
		free := w - 2*t.Space(4) - 2 - 3*t.Space(3) - t.Space(9) - t.Space(10) - 2*t.Space(4)
		bw, aw := brandW-t.Space(10), actW-2*t.Space(4)
		if bw+aw > free {
			actCap = max(t.Space(6), min(aw, max(free-bw, free/2)))
			brandCap = max(t.Space(6), free-actCap)
		}
	}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(root, "open", func() bool { return false })
	if !compact {
		*open = false
	}
	pick := func(i int, l string) {
		*open = false
		if l != *active {
			*active = l
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("SiteNav", "picked", "index", i)
		}
	}
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.NoShrink(true), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
			tile("sparkles", style.Palette.Accent, t.Space(8))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(brandCap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(brand).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(brandCap), style.SingleLine(true))
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1)), style.Justify(style.Center)).Children(func() {
			if compact {
				return
			}
			for i, l := range links {
				on := l == *active
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(l))
				// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := ui.ButtonBase().Label(l).Checked(on).Style(style.Direction(style.Vertical), style.Gap(t.Space(0.75)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(2)), style.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
				b.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(t.Text, unit(on || b.Hovered()))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					ui.Text(l).Style(style.FontSize(t.Rem(0.82)), style.FontWeight(style.Bold), style.TextColor(t.TextMuted.Mix(t.Text, unit(on || b.Hovered()))), style.NoShrink(true), style.SingleLine(true))
					// TODO(mygo 1.0): .Height(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					bar := ui.Box().Style(style.Height(t.Space(0.5)), style.Radius(999), style.Background(style.Palette.Accent))
					// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					bar.Width(t.Space(5) * bar.AnimateTo("lit", unit(on), ui.Snappy))
				})
				b.OnClick(func() {
					pick(i, l)
				})
			}
		})
		c.Key("action")
		button = action(act, "", true, actCap)
		if button.Clicked() {
			sound.Play(sound.Tap)
			kit.Log("SiteNav", "action")
		}
		if !compact {
			return
		}
		c.Key("menu")
		menu := arrow(o.Menu, "menu").Expanded(*open)
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		menu.OnClick(func() {
			*open = !*open
			if *open {
				sound.Play(sound.Open)
			}
			kit.Log("SiteNav", "menu", "open", *open)
		})
		ui.PopoverBase(menu, open, func(panel ui.Element) {
			panel.Margin(t.Space(1), 0, 0, 0).MinWidth(t.Space(48)).Padding(t.Space(1)).Gap(t.Space(0.5)).Radius(t.Radius).
				Background(style.Palette.Background).Border(1, style.Palette.Border).Shadow(0, 8, 24, 0, kit.Shade(0.16)).TransformOrigin(1, 0)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, style.Transform{Scale: 0.95}, 0)
			// TODO(mygo 1.0): .MaxHeight(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(t.Space(72)), style.Gap(t.Space(0.5))).Children(func() {
				for i, l := range links {
					on := l == *active
					c.Key(strconv.Quote(l))
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					item := kit.Press(ui.ButtonBase().Label(l).Style(style.Width(style.Fill), style.Direction(style.Horizontal), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1.5), t.Space(2)), style.Radius(t.Radius)).Checked(on))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					item.Background(item.AnimateColor("bg", style.Palette.SurfaceHover.Alpha(unit(item.Hovered())), ui.Snappy))
					item.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.Accent, unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(l).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.TextColor(t.Text.Mix(t.Accent, unit(on))), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						// TODO(mygo 1.0): .Opacity(unit(on)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						glyph("check", 14).Style(style.TextColor(style.Palette.Accent), style.Opacity(unit(on)))
					})
					item.OnClick(func() {
						pick(i, l)
					})
				}
			})
		})
	})
	return root, button
}
