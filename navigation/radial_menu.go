package navigation

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RadialMenuOptions 调整 RadialMenu。
type RadialMenuOptions struct {
	// 在处理工具时交错间隔 0 到 70 毫秒；零时 28 毫秒。
	Stagger time.Duration
	// Radius 是the fan reach, 44 to 104；68 when zero。
	Radius float32
	// OnPick 使用刚刚选取的工具的索引运行。
	OnPick func(i int)
}

const (
	radialMenuButton = 56
	radialMenuTool   = 44
)

// Clipf 将 v 保持在 lo 和 hi 内。
func clampf(v, lo, hi float32) float32 {
	return min(max(v, lo), hi)
}

// RadialMenu 将工具隐藏在一个圆形按钮后面。按下按钮即可转动
// 加号变成十字形，并将工具排列成半圆；采摘
// 一个工具可以标记它并将风扇折叠起来。
//
// 1.0 中 the fold lives in signals (open, selected) and each tool's deal-out in
// 持久的 ui.Animated。这些工具仅在打开（ui.Show）时构建，因此
// 折叠扇漏气无工具标签；它们的行进、缩放和淡入淡出是 func 绑定
// 读取该动画，窗口在绘制时跟随该动画并请求帧
// 当它移动时。每个工具的 Animation.Delay 是交错的。
func RadialMenu(items []NavItem, o RadialMenuOptions) ui.Element {
	c := ui.Current()
	if len(items) < 2 || len(items) > 6 {
		panic(fmt.Sprintf("navigation: RadialMenu wants 2 to 6 tools, got %d", len(items)))
	}
	for _, it := range items {
		if it.Label == "" {
			panic("navigation: RadialMenu tools need labels")
		}
		icon.Must(it.Icon)
	}
	if o.Stagger == 0 {
		o.Stagger = 28 * time.Millisecond
	}
	o.Stagger = min(max(o.Stagger, 0), 70*time.Millisecond)
	if o.Radius == 0 {
		o.Radius = 68
	}
	o.Radius = clampf(o.Radius, 44, 104)

	size := 2*o.Radius + radialMenuTool
	holder := ui.Box().Style(style.Width(size), style.Height(size)).Role(ui.RoleGroup).Label("Tool fan")
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	selected := ui.NewSignal(-1)
	cx, cy := size/2, size/2
	n := len(items)

	// 每个工具都有一个处理弹簧，由其索引延迟，因此它们级联。
	outs := make([]*ui.Animated, n)
	hovers := make([]*ui.Signal[bool], n)
	for i := range outs {
		outs[i] = ui.NewAnimated(0, ui.Animation{
			Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.3},
			Delay:  time.Duration(i) * o.Stagger,
		})
		hovers[i] = ui.NewSignal(false)
	}
	// hrefAmt 可以平滑工具的悬停凹凸，除非桌面要求减少运动。
	hoverAmt := func(i int) func() float32 { return func() float32 { return unit(hovers[i].Get()) } }
	if !ui.Untrack(c.Preferences).ReduceMotion {
		amt := make([]*ui.Animated, n)
		for i := range amt {
			amt[i] = ui.Spring(func() float32 { return unit(hovers[i].Get()) }, ui.SpringOptions{Duration: 160 * time.Millisecond, Bounce: 0.3})
		}
		hoverAmt = func(i int) func() float32 { return amt[i].Get }
	}
	turn := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 380 * time.Millisecond, Bounce: 0.25}})

	deal := func(on bool) {
		open.Set(on)
		for i := range outs {
			if on {
				outs[i].Jump(0)
				outs[i].Set(1)
			}
		}
		if on {
			turn.Set(1)
		} else {
			turn.Set(0)
		}
	}

	holder.Children(func() {
		ui.Show(open, func() {
			for i := 0; i < n; i++ {
				a := math.Pi * (1 - float64(i)/float64(n-1))
				dx := float32(math.Cos(a)) * o.Radius
				dy := -float32(math.Sin(a)) * o.Radius
				k := outs[i].Get
				hv := hoverAmt(i)
				// 工具是一个圆形按钮，因此需要焦点并单击。
				tool := kit.Press(ui.ButtonBase().Key(i).Label(items[i].Label).Tooltip(items[i].Label))
				tool.OnHover(hovers[i].Set)
				tool.Style(
					style.Position(style.Absolute),
					style.Left(func() float32 { return cx - radialMenuTool/2 + dx*k() }),
					style.Top(func() float32 { return cy - radialMenuTool/2 + dy*k() }),
					style.Width(radialMenuTool), style.Height(radialMenuTool), style.Radius(radialMenuTool/2),
					style.Background(func() style.Color {
						if i == selected.Get() {
							return style.Palette.Text
						}
						return style.Palette.Surface
					}),
					style.Align(style.Center), style.Justify(style.Center),
					style.ScaleX(func() float32 { return clampf(k(), 0, 1.2) * (1 + 0.08*hv()) }),
					style.ScaleY(func() float32 { return clampf(k(), 0, 1.2) * (1 + 0.08*hv()) }),
					style.Opacity(func() float32 { return clampf(k()*1.4, 0, 1) }),
					style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.06)}),
				)
				tool.Children(func() {
					ui.Icon(icon.Must(items[i].Icon)).Style(style.Width(18), style.Height(18)).Style(style.TextColor(func() style.Color {
						if i == selected.Peek() {
							return style.Palette.Surface
						}
						return style.Palette.Text
					}))
				})
				kit.Click(tool, sound.Tap, func() {
					selected.Set(i)
					deal(false)
					kit.Log("RadialMenu", "pick", "index", i)
					if o.OnPick != nil {
						o.OnPick(i)
					}
				})
			}
		})

		btn := kit.Press(ui.ButtonBase().Key("button").Label("Tool fan").Tooltip("Tool fan").
			Style(style.Position(style.Absolute), style.Left(cx-radialMenuButton/2), style.Top(cy-radialMenuButton/2),
				style.Radius(radialMenuButton/2), style.Background(style.Palette.Surface),
				style.Align(style.Center), style.Justify(style.Center),
				style.Width(radialMenuButton), style.Height(radialMenuButton),
				style.Hover(style.Background(style.Palette.SurfaceHover)),
				ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})))
		kit.Click(btn, sound.Toggle, func() { deal(!open.Peek()) })
		btn.Children(func() {
			ui.Icon(icon.Must("plus")).Style(style.Width(20), style.Height(20)).Style(style.TextColor(style.Palette.Text)).
				Style(style.Rotate(func() float32 { return 45 * turn.Get() }))
		})
	})
	return holder
}
