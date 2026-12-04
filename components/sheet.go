package components

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// SheetProps 配置底部 Sheet（移动风格的弹层）。
type SheetProps struct {
	Title      string
	MaxHeight  float32 // 0 使用窗口高度的 80%
	Rounded    bool    // 顶部圆角把手样式
	NoKeyboard bool
	CloseLabel string
}

// sheetAnim 是 Sheet 上滑/下滑的动画参数。
var sheetAnim = ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.CubicBezier(0.32, 0.72, 0, 1)}

// Sheet 在底部绘制一个可上滑弹出的面板，*open 控制显隐，点击遮罩或 Esc 关闭。
//
// 适合筛选、分享、操作菜单等从底部升起的场景。content 在 ui.Scroll 内绘制，
// 高度随内容增长但不超过 MaxHeight。
func Sheet(c *ui.Context, open *bool, p SheetProps, content func()) {
	if open == nil {
		panic("components.Sheet: open must not be nil")
	}
	t := c.Theme()
	holder := ui.Box(c).Absolute().Size(0, 0)
	target := float32(0)
	if *open {
		target = 1
	}
	shown := holder.AnimateTo("shown", target, sheetAnim)
	if !*open && shown <= 0 {
		return
	}
	closeLabel := orDefaultStr(p.CloseLabel, "Close")
	ui.Overlay(c, func() {
		ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Background(ui.RGB(0, 0, 0).Alpha(0.35 * shown)).
			IgnoreInput(!*open)
		col := ui.Column(c).Absolute().Left(0).Right(0).Bottom(0).
			Role(ui.RoleDialog).Label(p.Title).
			Background(t.Surface).TextColor(t.Text).
			MaxHeightPercent(80).Opacity(shown).
			Translate(0, (1-shown)*120)
		if p.Rounded {
			col.Radius(16, 16, 0, 0)
		}
		if !*open {
			col.IgnoreInput(true)
		} else if !p.NoKeyboard && col.OverlayShortcut(0, ui.KeyEscape) {
			*open = false
		}
		col.Children(func() {
			// 顶部把手，提示可下滑关闭。
			ui.Row(c).Shrink(0).Height(24).Justify(ui.Center).AlignItems(ui.Center).
				Children(func() { ui.Box(c).Size(36, 4).Radius(2).Background(t.Border) })
			ui.Row(c).Shrink(0).Padding(0, 16, 8, 16).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).
				Children(func() {
					ui.Text(c, p.Title).FontSize(14).FontWeight(600).Grow(1).SingleLine()
					if floatCloseBtn(c, t, closeLabel).Clicked() {
						*open = false
					}
				})
			ui.Scroll(c).Grow(1).Shrink(1).Padding(0, 16, 16, 16).Children(content)
		})
	})
}
