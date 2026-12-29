package marketing

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	mygotheme "github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SiteNavOptions word the bar; Menu labels the narrow menu button.
type SiteNavOptions struct{ Menu string }

// SiteNav folds its links into a menu; cue Open.
func SiteNav(brand string, links []string, active *string, act string, o SiteNavOptions) (root, button ui.Element) {
	if strings.TrimSpace(brand) == "" || strings.TrimSpace(act) == "" || len(links) == 0 || active == nil || *active != "" && !slices.Contains(links, *active) {
		panic(fmt.Sprintf("marketing: SiteNav %q needs links, an action and an active link among them", brand))
	}
	unique("SiteNav", links)
	def(&o.Menu, "Menu")
	t := theme()
	root = ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(t.Space(2.5), t.Space(4)), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border), style.Background(style.Palette.
		Background)).Role(ui.RoleToolbar)
	kit.Arrive(root, style.Transform{Y: -t.Space(2)}, 0)
	// The bar is measured once it has a box: w holds that width, and every
	// bound below reads it, so the fold follows a resize.
	w := ui.NewSignal(root.LayoutBounds().W)
	kit.Settle(root, []float32{w.Peek()}, func() []float32 {
		w.Set(root.LayoutBounds().W)
		return []float32{w.Peek()}
	})
	bold := func(s string, size float32) float32 {
		return ui.ShapeText(s, style.Of(style.FontSize(size), style.FontWeight(700)), 0).Width
	}
	need := float32(len(links)-1) * t.Space(1)
	for _, l := range links {
		need += bold(l, t.Rem(0.82)) + 2*t.Space(2)
	}
	brandW := t.Space(10) + min(bold(brand, t.Rem(0.95)), t.Space(40))
	actW := min(bold(act, t.Rem(0.84)), t.Space(60)) + 2*t.Space(4)
	// Room left for links beside brand, action, padding and gaps.
	room := func() float32 { return w.Get() - 2*t.Space(4) - 2 - brandW - actW - 2*t.Space(3) }
	compact := func() bool { return w.Get() > 0 && room() < need }
	// Compact: brand and action share what Menu leaves.
	caps := func() (brand, act float32) {
		brand, act = t.Space(40), t.Space(60)
		if !compact() {
			return
		}
		free := w.Get() - 2*t.Space(4) - 2 - 3*t.Space(3) - t.Space(9) - t.Space(10) - 2*t.Space(4)
		bw, aw := brandW-t.Space(10), actW-2*t.Space(4)
		if bw+aw > free {
			act = max(t.Space(6), min(aw, max(free-bw, free/2)))
			brand = max(t.Space(6), free-act)
		}
		return
	}
	// The menu and the picked link are signals: the view is assembled once,
	// so only what binds to them can move when they do.
	menuOpen := ui.NewSignal(false)
	kit.TrackOpen(menuOpen)
	sel := ptrString(active)
	pick := func(i int, l string) {
		menuOpen.Set(false)
		if l != sel.Peek() {
			sel.Set(l)
			sound.Play(sound.Tap)
			kit.Log("SiteNav", "picked", "index", i)
		}
	}
	root.Children(func() {
		ui.Row().Style(style.NoShrink(true), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
			tile("sparkles", style.Palette.Accent, t.Space(8))
			ui.Text(brand).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(func() float32 { b, _ := caps(); return b }), style.SingleLine(true))
		})
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1)), style.Justify(style.Center)).Children(func() {
			ui.Show(func() bool { return !compact() }, func() {
				for i, l := range links {
					on := func() bool { return sel.Get() == l }
					b := ui.ButtonBase().Label(l).Checked(on).Style(style.Direction(style.Vertical), style.Gap(t.Space(0.75)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(2)), style.Radius(t.Radius)).Key(strconv.Quote(l))
					bHot := kit.
						Hover(b)

					b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
						return t.Background.Mix(t.SurfaceHover, unit(bHot.Get()))
					}, ui.Snappy).Get))
					b.Children(func() {
						ui.Text(l).Style(style.FontSize(t.Rem(0.82)), style.FontWeight(style.Bold), style.TextColor(ui.AnimateColorTo(func() style.Color { return t.TextMuted.Mix(t.Text, unit(on() || bHot.Get())) }, ui.Snappy).Get), style.NoShrink(true), style.SingleLine(true))
						// The underline grows to full width on the active link.
						lit := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
						ui.Box().Style(style.Height(t.Space(0.5)), style.Radius(999), style.Background(style.Palette.Accent)).Style(style.Width(func() float32 { return t.Space(5) * lit.Get() }))
					})
					b.OnClick(func() {
						pick(i, l)
					})
				}
			})
		})
		button = action(act, "", true, func() float32 { _, a := caps(); return a }).Key("action")
		button.OnClick(func() {
			sound.Play(sound.Tap)
			kit.Log("SiteNav", "action")
		})
		ui.Show(compact, func() {
			menu := arrow(o.Menu, "menu").Expanded(menuOpen).Key("menu")
			menu.OnClick(func() {
				next := !menuOpen.Peek()
				menuOpen.Set(next)
				if next {
					sound.Play(sound.Open)
				}
				kit.Log("SiteNav", "menu", "open", next)
			})
			ui.PopoverBase(menu, menuOpen, func(panel ui.Element) {
				// 本包有个同名的 theme() 函数（helpers.go：取一次当帧主题），裸名导入
				// 会把它顶掉，所以这里的库主题叫 mygotheme。
				panel.Style(style.Margin(t.Space(1), 0, 0, 0)).Style(style.MinWidth(t.Space(48))).Style(style.Padding(t.Space(1))).Style(style.Gap(t.Space(0.5))).Style(style.Radius(t.Radius)).Style(style.Background(style.Palette.Background)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Style(mygotheme.Cast(mygotheme.LayerOverlay)).Style(style.Origin(1, 0))
				kit.Arrive(panel, style.Transform{Scale: 0.95}, 0)
				ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(t.Space(72)), style.Gap(t.Space(0.5))).Children(func() {
					for i, l := range links {
						on := func() bool { return sel.Get() == l }
						item := kit.Press(ui.ButtonBase().Label(l).Style(style.Width(style.Fill), style.Direction(style.Horizontal), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1.5), t.Space(2)), style.Radius(t.Radius)).Checked(on)).Key(strconv.Quote(l))
						itemHot := kit.Hover(
							item)

						item.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(itemHot.Get())) }, ui.Snappy).Get))
						item.Children(func() {
							ui.Text(l).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.TextColor(ui.AnimateColorTo(func() style.Color { return t.Text.Mix(t.Accent, unit(on())) }, ui.Snappy).Get), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
							glyph("check", 14).Style(style.TextColor(style.Palette.Accent), style.Opacity(func() float32 { return unit(on()) }))
						})
						item.OnClick(func() {
							pick(i, l)
						})
					}
				})
			})
		})
	})
	return root, button
}
