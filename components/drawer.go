package components

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// DrawerSide 指定抽屉从哪条屏幕边缘滑入。
type DrawerSide int

const (
	DrawerLeft DrawerSide = iota
	DrawerRight
	DrawerTop
	DrawerBottom
)

// DrawerProps 配置 Drawer。零值即右侧、320 宽、带遮罩、可关闭。
type DrawerProps struct {
	Title      string
	Side       DrawerSide
	Size       float32 // 展开轴尺寸；0 使用默认 320（水平）/ 240（垂直）
	Actions    func()
	Footer     func()
	NoClose    bool
	NoKeyboard bool
	CloseLabel string
}

// drawerAnim 是抽屉滑入/滑出的动画参数。
var drawerAnim = ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.CubicBezier(0.32, 0.72, 0, 1)}

// Drawer 在窗口之上绘制一个贴边滑入的抽屉，*open 控制显隐。
//
// 与 FloatingPanel 一样不占布局空间；水平抽屉从左右滑入、垂直从上下滑入。
// 遮罩点击、Esc、关闭按钮均可关闭（后两者可禁用）。content 在 ui.Scroll 内绘制。
func Drawer(c *ui.Context, open *bool, p DrawerProps, content func()) {
	if open == nil {
		panic("components.Drawer: open must not be nil")
	}
	t := c.Theme()
	holder := ui.Box(c).Absolute().Size(0, 0)
	target, anim := float32(0), drawerAnim
	if *open {
		target = 1
	}
	shown := holder.AnimateTo("shown", target, anim)
	if !*open && shown <= 0 {
		return
	}
	horizontal := p.Side == DrawerLeft || p.Side == DrawerRight
	size := p.Size
	if size <= 0 {
		if horizontal {
			size = 320
		} else {
			size = 240
		}
	}
	closeLabel := orDefaultStr(p.CloseLabel, "Close")
	ui.Overlay(c, func() {
		// 遮罩：淡入，点击关闭。
		ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Background(ui.RGB(0, 0, 0).Alpha(0.35 * shown)).
			IgnoreInput(!*open)
		// 面板贴边，用位移实现滑入。
		panel := ui.Column(c).Absolute().Role(ui.RoleDialog).Label(p.Title).
			Background(t.Surface).TextColor(t.Text)
		offset := (1 - shown) * size
		switch p.Side {
		case DrawerLeft:
			panel.Top(0).Bottom(0).Left(0).Width(size).Translate(-offset, 0)
		case DrawerRight:
			panel.Top(0).Bottom(0).Right(0).Width(size).Translate(offset, 0)
		case DrawerTop:
			panel.Left(0).Right(0).Top(0).Height(size).Translate(0, -offset)
		case DrawerBottom:
			panel.Left(0).Right(0).Bottom(0).Height(size).Translate(0, offset)
		}
		if !*open {
			panel.IgnoreInput(true)
		} else {
			if !p.NoKeyboard && panel.OverlayShortcut(0, ui.KeyEscape) {
				*open = false
			}
		}
		panel.Children(func() {
			drawerHeader(c, t, open, p, closeLabel)
			ui.Scroll(c).Grow(1).Shrink(1).Padding(12, 16).Children(content)
			if p.Footer != nil {
				ui.Row(c).Shrink(0).Gap(8).Padding(12, 16).
					AlignItems(ui.Center).Justify(ui.End).
					BorderWidth(1, 0, 0, 0).BorderColor(t.Border).
					Children(p.Footer)
			}
		})
	})
}

// drawerHeader 绘制抽屉标题栏，含标题、操作区与关闭按钮。
func drawerHeader(c *ui.Context, t *ui.Theme, open *bool, p DrawerProps, closeLabel string) {
	ui.Row(c).Shrink(0).MinHeight(48).Padding(8, 16).Gap(8).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).
		Children(func() {
			ui.Text(c, p.Title).FontSize(14).FontWeight(600).SingleLine().Grow(1).Basis(0)
			ui.Row(c).Shrink(0).Gap(4).AlignItems(ui.Center).MarginEnd(-4).Children(func() {
				if p.Actions != nil {
					p.Actions()
				}
				if !p.NoClose {
					if floatCloseBtn(c, t, closeLabel).Clicked() {
						*open = false
					}
				}
			})
		})
}
