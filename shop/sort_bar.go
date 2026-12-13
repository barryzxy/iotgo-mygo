package shop

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SortBarOptions 文案化bar；Count 取 the product count.。
type SortBarOptions struct{ Count, Sort string }

// SortBar 显示the count and a sort menu；cue Select。
func SortBar(count int, sort *string, choices []string, o SortBarOptions) ui.Element {
	c := ui.Current()
	if count < 0 || sort == nil || len(choices) == 0 {
		panic("shop: SortBar needs a count and choices")
	}
	for i, ch := range choices {
		if ch == "" || slices.Index(choices, ch) != i {
			panic(fmt.Sprintf("shop: SortBar choice %q must be unique text", ch))
		}
	}
	if !slices.Contains(choices, *sort) {
		panic(fmt.Sprintf("shop: SortBar sort %q is not a choice", *sort))
	}
	def(&o.Count, "%d products")
	def(&o.Sort, "Sort by")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, 0, t.Space(2), 0), s.BorderColor(s.Palette.
		Border), s.BorderWidth(0, 0, 1, 0)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	// 开合与当前排序都住信号：排序写回宿主 *sort，展开态驱动箭头与勾选。
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	sortSig := ptrString(sort)
	root.Children(func() {
		kit.Numeric(fmt.Sprintf(o.Count, count)).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).
			ContentTransition(ui.ContentTransition{Numeric: true})
		trigger := kit.Press(ui.ButtonBase().Label(o.Sort).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border)).Expanded(open.Get))
		// 悬停走 wireHover：交互态住信号，底色在动画值里读它，不再每帧轮询 Hovered()。
		hov := wireHover(trigger)
		trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(open.Get() || hov.Get())) }, ui.Snappy).Get))
		trigger.Children(func() {
			ui.Icon(icon.Must("arrow-down-wide-narrow")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			kit.Muted(o.Sort).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
			ui.Text(sortSig.Get).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
			chev := ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			// 箭头翻转绑动画值：展开态变化时 turn.Get 平滑补间，Rotate 读它。
			turn := ui.AnimateTo(func() float32 { return unit(open.Get()) }, ui.Snappy)
			chev.Style(s.Rotate(func() float32 { return 180 * turn.Get() }))
		})
		trigger.OnClick(func() {
			open.Set(!open.Get())
		})
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.MinWidth(t.Space(44))).Style(s.Padding(t.Space(1))).Style(s.Gap(t.Space(0.5))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(0.5))).Children(func() {
				for i, ch := range choices {
					on := func() bool { return ch == sortSig.Get() }
					item := kit.Press(ui.ButtonBase().Label(ch).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(ch)
					// 悬停底色走 s.Hover：交互态是属性，不再每帧轮询 Hovered()。
					item.Style(s.Hover(s.Background(s.Palette.SurfaceHover)), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
					item.Children(func() {
						ui.Text(ch).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						// 勾选随 on() 淡入淡出：命中当前排序才可见。
						check := ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.Accent))
						pop := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
						check.Style(s.Opacity(func() float32 { return pop.Get() }))
					})
					item.OnClick(func() {
						open.Set(false)
						if !on() {
							sortSig.Set(ch)
							sound.Play(sound.Select)
							kit.Log("SortBar", "selected", "index", i)
						}
					})
				}
			})
		})
	})
	return root
}
