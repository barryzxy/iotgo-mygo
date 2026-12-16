package overlay

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FloatingPanelOptions 调整 FloatingPanel。
type FloatingPanelOptions struct {
	Height float32
}

// FloatingPanel 可以在任何地方拖动，并在界内弹回来。
func FloatingPanel(title string, at *ui.Point, o FloatingPanelOptions, content func()) ui.Element {
	if title == "" || at == nil || content == nil || !finite(at.X) || !finite(at.Y) || !finite(o.Height) || o.Height < 0 {
		panic(fmt.Sprintf("overlay: FloatingPanel %q needs a finite place, height and content", title))
	}
	t := ui.Untrack(ui.Current().Theme)
	h := o.Height
	if h == 0 {
		h = t.Space(80)
	}
	root := ui.Box().Style(style.Width(style.Fill), style.Height(h), style.Radius(t.Radius), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	pos := ptrPoint(at)
	root.Children(func() {
		// Left/Top 钉在 0：位置只有一处来源——Draggable 把偏移当姿态画。再拿同一个
		// 信号写一遍 Left，面板就走到两倍远，第二次按下的落点也就落到它外面去了。
		panel := ui.Column().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Width(t.Space(60)), style.Padding(theme.InsetCard.Pad()), style.Gap(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Role(ui.RoleGroup).Label(title)
		// 装配那一轮 LayoutBounds 还是 0，量不到能拖到哪儿，所以界限先挂着无穷大的
		// 盒子给 Draggable（它存的是指针），等绘制时量出买家与自己的盒子再把值写
		// 进去。旧写法是「量到了才传 Bounds」，于是永远传不进去：面板能被拖出窗口，
		// 松手也不夹。先给 +Inf 而不是 0：传 Bounds 的那一轮里，位置已被夹一遍，0 会
		// 把宿主给的初始位置压回原点。
		inf := float32(math.Inf(1))
		lim := &ui.Rect{W: inf, H: inf}
		room := func() []float32 {
			a, b := root.LayoutBounds(), panel.LayoutBounds()
			// 上一句光靠 +Inf 保不住：装配那一轮 room 先跑一趟，a 与 b 同为 0，
			// 无门就把 lim 写成 {0,0}，紧接着 Draggable 绑 offset 就把宿主记住的位置夹回
			// 原点，还把 0 写回它的指针（探针实测 at{60,30} 落回 {0,0}）。量到盒子才改写。
			if a.W > 0 && a.H > 0 {
				lim.W, lim.H = max(0, a.W-b.W), max(0, a.H-b.H)
			}
			return []float32{a.W, max(0, a.W-b.W), max(0, a.H-b.H)}
		}
		used := room()
		kit.Settle(root, used, room)
		drag := ui.DraggableOptions{Animation: ui.Bouncy, Bounds: lim}
		start := pos.Peek()
		drag.OnSettle = func(p ui.Point) {
			if p != start {
				root.SetChanged()
				sound.Play(sound.Drop)
				kit.Log("FloatingPanel", "moved")
				start = p
			}
		}
		panel.Draggable(pos, drag).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				ui.Icon(icon.Must("grip-horizontal")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx), style.TextColor(style.Palette.TextMuted))
				ui.Text(title).Style(style.FontWeight(style.Bold), style.SingleLine(true))
			})
			content()
		})
	})
	return root
}
