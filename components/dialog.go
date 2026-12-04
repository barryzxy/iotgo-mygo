package components

// dialog.go 是窗口中央的模态对话框。
//
// 底座选 ui.DialogBase 而不是 ui.Modal，也不是像 Sheet 那样自己铺 Overlay：
// Modal 有主题的样貌却给不了标题行、右上角关闭和底部按钮，而自绘 Overlay 要
// 把「Escape 关闭、点遮罩关闭、焦点进得来也回得去、关闭后还给触发它的控件」
// 这些DialogBase 已经做完的事重做一遍。样式部分（圆角、底色、描边、投影）
// 照 drawer/sheet 同一档走 theme.Paint(theme.LayerOverlay)。
//
// 危险操作不在这里兜底：确认删除这类要走 holdDanger 或宿主自己的二次确认，
// 对话框只负责把话说清楚。

import (
	"cmp"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// DialogProps 配置对话框，零值即可用（宽度按内容、画关闭按钮、点外面就关）。
type DialogProps struct {
	// Title 是标题行的文字；空则连标题行一起省掉。
	Title string
	// Description 是标题下面一行的补充说明（要改哪几台设备、影响是什么）。
	Description string
	// Width 是面板宽度（DIP）；0 表示按内容排。两种情况都不超过窗口的 90%。
	Width float32
	// MaxHeight 是内容区最高的 DIP 数；0 用窗口的 70%。只在 Scroll 时用得到。
	MaxHeight float32
	// Scroll 让内容区自己滚动，长表单与上千行的点表预览靠它才不会顶出窗口。
	Scroll bool
	// Footer 画在面板底部，右对齐——主行动在最顺手的那一边。
	Footer func()
	// NoClose 不画右上角的关闭按钮（自带「取消」「确定」的表单常用）。
	NoClose bool
	// CloseLabel 是关闭按钮的无障碍名，空时用 "Close"。
	CloseLabel string
	// Persistent 拦住点遮罩与 Escape：草稿还没保存时用，关不关由宿主说。
	Persistent bool
}

// Dialog 在 *open 为真时画对话框，返回这一帧是不是用户自己关掉了它
// （点遮罩或按 Escape；右上角的关闭按钮也走这条路）。
//
// content 在面板主体里画。要自己加「取消/保存」请在 Footer 里画按钮并置
// *open = false——Dialog 不猜你的按钮是什么意思。
func Dialog(c *ui.Context, open *bool, p DialogProps, content func()) (dismissed bool) {
	if open == nil {
		panic("components.Dialog: open must not be nil")
	}
	var panel ui.Element
	var closed bool
	built := false
	ui.DialogBase(c, open, func(backdrop, box ui.Element) {
		built = true
		pal := theme.Palette(c)
		t := c.Theme()
		backdrop.Background(ui.RGB(0, 0, 0).Alpha(0.35))
		panel = box
		box.Role(ui.RoleDialog).Label(p.Title).MaxWidthPercent(90).
			Radius(theme.RadiiOf(c).LG).Background(pal.Surface).TextColor(t.Text).
			Border(1, pal.Border).GapY(theme.Space(c, 1))
		if p.Width > 0 {
			box.Width(p.Width)
		}
		theme.Paint(box, c, theme.LayerOverlay)
		box.Children(func() {
			drawDialogTitle(c, t, pal, open, &closed, p)
			drawDialogContent(c, p, content)
			if p.Footer != nil {
				ui.Row(c).Shrink(0).Grow(0).AlignItems(ui.Center).Justify(ui.End).
					Gap(theme.Space(c, 1.5)).Padding(theme.Space(c, 2), theme.Space(c, 3)).
					Children(p.Footer)
			}
		})
	})
	if !built {
		return false
	}
	dismissed = closed || panel.Dismissed()
	// 原生已经把 *open 置了假；要拦住就拨回去，下一帧它照样是开的。
	if dismissed && p.Persistent {
		*open = true
		return false
	}
	return dismissed
}

// drawDialogTitle 画标题与关闭按钮。没有标题也没有关闭按钮时整行省掉，
// 免得顶出一段谁也不看的空白。关闭按钮与点遮罩同等对待：都只置 *open
// 并通过 closed 报上去，要不要真关由 Dialog 按 Persistent 定。
func drawDialogTitle(c *ui.Context, t *ui.Theme, pal theme.Colors, open *bool, closed *bool, p DialogProps) {
	if p.Title == "" && p.NoClose {
		return
	}
	head := ui.Row(c).Shrink(0).Grow(0).AlignItems(ui.Center).
		Justify(ui.SpaceBetween).Gap(theme.Space(c, 2)).
		Padding(theme.Space(c, 3), theme.Space(c, 3), theme.Space(c, 1), theme.Space(c, 3))
	head.Children(func() {
		col := ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(theme.Space(c, .5))
		col.Children(func() {
			ui.Text(c, p.Title).Grow(0).Shrink(1).SingleLine().
				FontSize(theme.FontSize(c, 1.15)).FontWeight(600)
			if p.Description != "" {
				ui.Text(c, p.Description).Grow(0).Shrink(1).TextColor(pal.MutedForeground)
			}
		})
		if !p.NoClose {
			label := cmp.Or(p.CloseLabel, "Close")
			if floatCloseBtn(c, t, label).Clicked() {
				*open = false
				*closed = true
			}
		}
	})
}

// drawDialogContent 画主体：要滚就把高度框住，让长内容自己滚，
// 不滚就贴着内容排（对话框不该在内容短时留一大块空白）。
func drawDialogContent(c *ui.Context, p DialogProps, content func()) {
	body := ui.Scroll(c)
	if !p.Scroll {
		body = ui.Column(c)
	}
	body.Grow(0).Shrink(1).MinHeight(0)
	if p.Scroll {
		if p.MaxHeight > 0 {
			body.MaxHeight(p.MaxHeight)
		} else {
			body.MaxHeightPercent(70)
		}
	}
	body.Padding(theme.Space(c, 1), theme.Space(c, 3), theme.Space(c, 2), theme.Space(c, 3)).
		Children(content)
}
