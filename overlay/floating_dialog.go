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

// FloatingDialogOptions 调整 FloatingDialog。
type FloatingDialogOptions struct {
	Close     string
	Width     float32
	MaxHeight float32
}

// FloatingDialog 是一张带标题的卡片，指针可以把它拖到整页的任何地方。
func FloatingDialog(title string, open *bool, at *ui.Point, o FloatingDialogOptions, content func()) ui.Element {
	if title == "" || open == nil || at == nil || content == nil || !finite(at.X) || !finite(at.Y) {
		panic(fmt.Sprintf("overlay: FloatingDialog %q needs open, a finite place and content", title))
	}
	def(&o.Close, "Close")
	t := ui.Untrack(ui.Current().Theme)
	width := o.Width
	if width == 0 {
		width = t.Space(110)
	}
	maxH := o.MaxHeight
	if maxH == 0 {
		maxH = t.Space(100)
	}
	root := ui.Box()
	openSig := hostOpen(root, open)
	pos := ptrPoint(at)
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			frame := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0))
			frame.Children(func() {
				// Left/Top 钉在 0：位置只有一处来源——Draggable 把偏移当姿态画。再拿同一个
				// 信号写一遍 Left，面板就走到两倍远（探针实测宿主写 at.X 为 40 时面板坐到
				// 80），第二次按下的落点也就落到它外面去了。兄弟件 floating_panel 同规矩。
				panel := ui.Column().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Width(width), style.MaxHeight(maxH), style.Overflow(style.Clip), style.Padding(theme.InsetSection.Pad()), style.Gap(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Shadow(style.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: kit.Shade(0.2)})).Role(ui.RoleDialog).Label(title)
				// 装配那一轮 frame 与 panel 的盒子还量不到，界限先挂着无穷大的盒子给
				// Draggable（它存的是指针），等绘制时量出父盒与自己的盒子再把值写进去。
				// 不能一开工就写 {0,0}：Draggable 绑 offset 就发生在装配这一轮，0 会把宿主
				// 记住的上一次位置夹回原点，还把这个 0 写回它的指针。
				inf := float32(math.Inf(1))
				lim := &ui.Rect{W: inf, H: inf}
				room := func() []float32 {
					a, b := frame.LayoutBounds(), panel.LayoutBounds()
					if a.W > 0 && a.H > 0 {
						lim.W, lim.H = max(0, a.W-b.W), max(0, a.H-b.H)
					}
					return []float32{a.W, max(0, a.W-b.W), max(0, a.H-b.H)}
				}
				used := room()
				kit.Settle(root, used, room)
				drag := ui.DraggableOptions{Animation: ui.Snappy, Bounds: lim}
				start := pos.Peek()
				drag.OnSettle = func(p ui.Point) {
					if p != start {
						root.SetChanged()
						sound.Play(sound.Drop)
						kit.Log("FloatingDialog", "moved")
						start = p
					}
				}
				panel.Draggable(pos, drag)
				panel.OnShortcut(0, ui.KeyEscape, func() {
					openSig.Set(false)
					root.SetChanged()
				})
				panel.Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
						ui.Icon(icon.Must("grip-horizontal")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
						ui.Text(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.1)), style.Grow(1), style.SingleLine(true))
						shut := kit.Press(ui.ButtonBase().Label(o.Close).Tooltip(o.Close).Style(style.Width(t.Space(8)), style.Height(t.Space(8)), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius)))
						shutHot := wireHover(shut)
						shut.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(shutHot.Get())) }, ui.Snappy).Get)).Children(func() {
							ui.Icon(icon.Must("x")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
						})
						shut.OnClick(func() {
							openSig.Set(false)
							root.SetChanged()
						})
					})
					content()
				})
			})
		})
	})
	moved(openSig, "FloatingDialog", func() { sound.Play(sound.Open) }, func() { sound.Play(sound.Close) })
	return root
}
