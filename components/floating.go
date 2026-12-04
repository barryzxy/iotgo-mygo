package components

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
)

// FloatingPanelProps 配置 FloatingPanel 的外观和行为。
// 零值使用默认：右下角、640 宽、内容自适应高度、可 resize、可关闭、Esc 关闭、外部点击关闭。
type FloatingPanelProps struct {
	// Title 是面板标题，同时在无障碍树中命名面板。
	Title string
	// Actions 在标题栏关闭按钮左侧绘制操作控件。
	Actions func()
	// Footer 在内容下方绘制固定底栏（含操作按钮）。
	Footer func()
	// Placement 是锚定的窗口角落。
	Placement FloatingPlacement
	// Offset 是距角落内缘的距离；0 使用默认 8 DIPs。
	Offset float32
	// Width 是初始宽度；0 使用默认 640 DIPs。高度由内容决定。
	Width float32
	// Height 是固定高度；0 表示内容自适应。
	Height float32
	// MinWidth / MinHeight 是最小尺寸；0 使用默认 320 / 180。
	MinWidth, MinHeight float32
	// MaxWidth / MaxHeight 是拖拽上限；0 使用窗口宽度-16。
	MaxWidth, MaxHeight float32
	// NoResize 禁用自由边缘的拖拽 resize。
	NoResize bool
	// NoClose 隐藏关闭按钮。
	NoClose bool
	// NoKeyboard 禁用 Esc 关闭。
	NoKeyboard bool
	// NoOutsideClose 禁用点击外部关闭。
	NoOutsideClose bool
	// Mask 遮罩背景，阻止背景交互并启用 MyGo 模态焦点约束。
	Mask bool
	// CloseLabel 是关闭按钮的无障碍名；空时使用 "Close"。
	CloseLabel string
	// ResizeLabel 是 resize 手柄的无障碍名；空时使用 "Resize panel"。
	ResizeLabel string
	// OnResize 在用户拖拽 resize 时通知新尺寸。
	OnResize func(width, height float32)
}

// floatInAnim 是面板展开时的入场动画。
var floatInAnim = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(0.32, 0.72, 0, 1)}

// floatOutAnim 是面板关闭时的离场动画。
var floatOutAnim = ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 1, 1)}

// floatState 跟踪拖拽期间的面板尺寸，通过 ui.Local 保存。
type floatState struct {
	w, h       float32
	pressing   bool
	startW     float32
	startH     float32
	accX, accY float32
}

// FloatingPanel 在窗口内容之上绘制一个四角锚定的浮动面板，不占布局空间。
// *open 为 true 时面板可见；关闭按钮、Esc 或点击外部可关闭（各可独立禁用）。
//
// 面板默认非模态，背景仍可操作。p.Mask 为 true 时启用遮罩和模态焦点约束。
// 自由边缘（朝向窗口内部）可拖拽 resize。
//
// content 是面板主体内容的绘制函数，在 ui.Scroll 内执行。
// 调用 FloatingPanel 时不需要 c.Key，内部已使用独立身份。
func FloatingPanel(c *ui.Context, open *bool, p FloatingPanelProps, content func()) {
	if open == nil {
		panic("components.FloatingPanel: open must not be nil")
	}
	t := c.Theme()
	holder := ui.Box(c).Absolute().Size(0, 0)
	st := ui.Local(holder, "floating", func() floatState { return floatState{} })
	target, anim := float32(0), floatOutAnim
	if *open {
		target, anim = 1, floatInAnim
	}
	shown := holder.AnimateTo("shown", target, anim)
	dim := holder.AnimateTo("dim", target, ui.Animation{
		Duration: floatInAnim.Duration,
		Ease:     floatInAnim.Ease,
	})
	// 完全关闭且动画结束后不绘制，减少帧请求。
	if !*open && shown <= 0 && dim <= 0 {
		return
	}
	offset := orDefault(p.Offset, 8)
	far := max(0, 32-offset)
	closeLabel := orDefaultStr(p.CloseLabel, "Close")
	ui.Overlay(c, func() {
		if p.Mask {
			ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
				Background(ui.RGB(0, 0, 0).Alpha(0.35 * dim)).
				IgnoreInput(!*open)
		}
		frame := ui.Column(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).PassThrough()
		if p.Placement.isTop() {
			frame.Padding(offset, 0, far, 0)
		} else {
			frame.Padding(far, 0, offset, 0).Justify(ui.End)
		}
		if p.Placement.isLeft() {
			frame.PaddingStart(offset).PaddingEnd(far).AlignItems(ui.Start)
		} else {
			frame.PaddingStart(far).PaddingEnd(offset).AlignItems(ui.End)
		}
		frame.Children(func() {
			floatingBody(c, t, frame, open, st, shown, p, closeLabel, content)
		})
	})
}

// floatingBody 绘制面板主体：标题栏、内容滚动区、底栏及 resize 边缘。
func floatingBody(
	c *ui.Context, t *ui.Theme, frame ui.Element,
	open *bool, st *floatState, shown float32,
	p FloatingPanelProps, closeLabel string,
	content func(),
) {
	minW := orDefault(p.MinWidth, 320)
	minH := orDefault(p.MinHeight, 180)
	panel := ui.Box(c).
		Role(ui.RoleDialog).
		Label(p.Title).
		Shrink(1).
		Width(orDefault(p.Width, 640)).
		MaxWidthPercent(100).
		MaxHeightPercent(100).
		MinWidth(minW).
		MinHeight(minH)
	switch {
	case st.w > 0:
		panel.Width(st.w).Height(st.h)
	case p.Height > 0:
		panel.Height(p.Height)
	}
	// 入场动画：从锚角略微升起并淡入。
	rise, originY := float32(12), float32(1)
	if p.Placement.isTop() {
		rise, originY = -12, 0
	}
	scale := float32(0.98 + 0.02*shown)
	panel.TransformOrigin(1, originY).Scale(scale, scale).Translate(0, rise*(1-shown)).Opacity(shown)
	if !*open {
		panel.IgnoreInput(true)
	} else {
		if !p.NoKeyboard && panel.OverlayShortcut(0, ui.KeyEscape) {
			*open = false
		}
		if !p.NoOutsideClose && panel.PressedOutside() {
			*open = false
		}
	}
	panel.Radius(12).Children(func() {
		inner := ui.Column(c).Fill().Radius(12).Clip().
			Background(t.Surface).TextColor(t.Text).FontSize(14)
		inner.Children(func() {
			floatHeader(c, t, open, p, closeLabel)
			ui.Scroll(c).Grow(1).Shrink(1).Children(content)
			if p.Footer != nil {
				ui.Row(c).Shrink(0).Gap(8).Padding(12, 16).
					AlignItems(ui.Center).Justify(ui.End).
					BorderWidth(1, 0, 0, 0).BorderColor(t.Border).
					Children(p.Footer)
			}
		})
		if !p.NoResize {
			floatResizeEdges(c, t, panel, frame, st, minW, minH, p)
		}
	})
}

// floatHeader 绘制面板标题栏，包含标题文字、操作区和关闭按钮。
func floatHeader(c *ui.Context, t *ui.Theme, open *bool, p FloatingPanelProps, closeLabel string) {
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

// floatCloseBtn 绘制面板关闭按钮，使用 ButtonBase 保持键盘可访问性。
func floatCloseBtn(c *ui.Context, t *ui.Theme, label string) ui.Element {
	btn := ui.ButtonBase(c).Label(label).Tooltip(label).
		Size(28, 28).Padding(0).Radius(max(2, t.Radius-2)).
		Cursor(ui.CursorPointer).TextColor(t.TextMuted)
	if btn.Hovered() {
		btn.Background(t.Text.Alpha(0.07)).TextColor(t.Text)
	}
	btn.Children(func() {
		ui.Icon(c, lucide.X()).Size(18, 18)
	})
	return btn
}

// floatResizeEdges 绘制自由边缘的 resize 手柄，并更新面板尺寸状态。
func floatResizeEdges(
	c *ui.Context, t *ui.Theme, panel, frame ui.Element,
	st *floatState, minW, minH float32, p FloatingPanelProps,
) {
	winBounds := frame.LayoutBounds()
	maxW := orDefault(p.MaxWidth, winBounds.W-16)
	maxH := orDefault(p.MaxHeight, winBounds.H-16)
	anyHeld := false
	for i, e := range floatEdgesFor(p.Placement) {
		dx, dy, held := floatHandle(c.Key(i), t, e)
		if !held {
			continue
		}
		anyHeld = true
		if !st.pressing {
			b := panel.LayoutBounds()
			st.pressing, st.startW, st.startH, st.accX, st.accY = true, b.W, b.H, 0, 0
		}
		st.accX += dx
		st.accY += dy
		w, h := st.startW, st.startH
		switch {
		case e.left:
			w -= st.accX
		case e.right:
			w += st.accX
		}
		switch {
		case e.top:
			h -= st.accY
		case e.bottom:
			h += st.accY
		}
		st.w = clampF(w, minW, max(minW, maxW))
		st.h = clampF(h, minH, max(minH, maxH))
		if p.OnResize != nil {
			p.OnResize(st.w, st.h)
		}
	}
	if !anyHeld {
		st.pressing = false
	}
}

// orDefaultStr 在 s 为空时返回 fallback。
func orDefaultStr(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
