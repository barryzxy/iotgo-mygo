package components

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
)

// DraggablePanelProps 配置 DraggablePanel 的行为。
// 零值使用：默认右侧停靠、最小尺寸 0、无上限、不折叠、显示 toggle、有边框。
type DraggablePanelProps struct {
	// Placement 是面板停靠的容器边缘。
	Placement Placement
	// MinSize 是拖拽保留的最小尺寸（宽度或高度）；0 表示无下限。
	MinSize float32
	// MaxSize 是拖拽允许的最大尺寸；0 表示无上限。
	MaxSize float32
	// CollapseThreshold 大于零时，拖拽结束且尺寸 <= 此值则收起，并恢复拖动前的展开尺寸。
	CollapseThreshold float32
	// NoToggle 隐藏折叠/展开按钮。
	NoToggle bool
	// NoBorder 静止时不绘制分隔线；hover/drag 时仍出现。
	NoBorder bool
	// ResizeLabel 是 resize 手柄的无障碍名；空时使用 "Resize panel"。
	ResizeLabel string
	// CollapseLabel 是折叠按钮的无障碍名；空时使用 "Collapse panel"。
	CollapseLabel string
	// ExpandLabel 是展开按钮的无障碍名；空时使用 "Expand panel"。
	ExpandLabel string
}

// panelDragState 跟踪一次 resize 手势的状态，通过 ui.Local 保存。
type panelDragState struct {
	pressing   bool
	start, raw float32
}

// panelResizeAnim 复用 panel_resize.go 中定义的动画（250ms）。
var panelDragAnim = ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.CubicBezier(0, 0, 0.2, 1)}

// DraggablePanel 在容器指定边缘显示内容面板，*size 为展开尺寸（水平时是宽，垂直时是高），
// *expanded 控制展开/收起状态。
//
// 拖拽分隔条调整面板尺寸；分隔条上的按钮折叠/展开面板。
// CollapseThreshold 触发拖拽折叠：尺寸 <= threshold 时自动收起，并恢复原 size。
// 折叠时面板宽度/高度动画到零，内容保持原尺寸裁剪而不挤压。
//
// 调用前需 c.Key("draggable-panel") 给予稳定身份。
func DraggablePanel(c *ui.Context, size *float32, expanded *bool, p DraggablePanelProps, content func()) ui.Element {
	if size == nil || expanded == nil {
		panic("components.DraggablePanel: size and expanded must not be nil")
	}
	t := c.Theme()
	horizontal := p.Placement == PlacementRight || p.Placement == PlacementLeft
	resizeLabel := orDefaultStr(p.ResizeLabel, "Resize panel")

	root := ui.Box(c).Shrink(0).AlignSelf(ui.Stretch).ZIndex(1)
	drag := ui.Local(root, "drag", func() panelDragState { return panelDragState{} })

	var dx, dy float32
	var held bool
	var handle ui.Element
	root.Children(func() {
		// 内容区域：裁剪并绝对定位，展开时按 size 固定，折叠时保持 size 但被外层裁剪。
		ui.Box(c).Fill().Clip().Children(func() {
			body := ui.Column(c).Absolute()
			switch p.Placement {
			case PlacementLeft:
				body.Right(0).Top(0).Bottom(0).Width(*size)
			case PlacementTop:
				body.Bottom(0).Left(0).Right(0).Height(*size)
			case PlacementBottom:
				body.Top(0).Left(0).Right(0).Height(*size)
			default: // PlacementRight
				body.Left(0).Top(0).Bottom(0).Width(*size)
			}
			body.Children(content)
		})

		// resize 手柄：ButtonBase 支持键盘（方向键调尺寸）和焦点环。
		handle = edgePosition(ui.ButtonBase(c).Absolute(), p.Placement, -4, 8).
			Role(ui.RoleSeparator).Label(resizeLabel)
		if horizontal {
			handle.Cursor(ui.CursorResizeColumn)
		} else {
			handle.Cursor(ui.CursorResizeRow)
		}
		dx, dy, held = handle.Dragged()

		// 分隔线：静止时 noBorder 则透明；hover/drag 时显示 accent。
		seamColor := t.Border
		if p.NoBorder {
			seamColor = t.Border.Alpha(0)
		}
		switch {
		case held:
			seamColor = t.Accent
		case handle.Hovered():
			seamColor = t.Text.Alpha(0.18)
		}
		edgePosition(ui.Box(c).Absolute().IgnoreInput(true), p.Placement, 0, 1).
			Background(root.AnimateColor("seam", seamColor, seamFadeAnim))

		// 折叠/展开按钮。
		if !p.NoToggle {
			panelToggleBtn(c, t, root, expanded, p)
		}
	})

	// 键盘 resize：方向键微调（每按一次 10 DIPs）。
	if handle.Focused() {
		step := float32(10)
		if horizontal {
			if handle.Shortcut(0, ui.KeyLeft) {
				*size = max(*size-step, p.MinSize)
			}
			if handle.Shortcut(0, ui.KeyRight) {
				*size += step
			}
		} else {
			if handle.Shortcut(0, ui.KeyUp) {
				*size = max(*size-step, p.MinSize)
			}
			if handle.Shortcut(0, ui.KeyDown) {
				*size += step
			}
		}
		if p.MaxSize > 0 {
			*size = min(*size, p.MaxSize)
		}
	}
	applyPanelResizeFromDrag(dx, dy, held, size, expanded, drag, p)

	// 计算当前可见尺寸（动画值）。
	target := float32(0)
	if *expanded {
		target = *size
	}
	var current float32
	if drag.pressing {
		current = root.Jump("size", target)
	} else {
		current = root.AnimateTo("size", target, panelDragAnim)
	}
	if horizontal {
		root.Width(current)
	} else {
		root.Height(current)
	}
	return root
}

// applyPanelResizeFromDrag 处理拖拽手势，更新 size/expanded，使用 panelDragState。
// 这是 applyPanelResize 的薄封装，保持内部一致性。
func applyPanelResizeFromDrag(dx, dy float32, held bool, size *float32, expanded *bool, d *panelDragState, p DraggablePanelProps) {
	if held && !d.pressing {
		d.pressing, d.start, d.raw = true, *size, *size
	}
	if held {
		switch p.Placement {
		case PlacementRight:
			d.raw -= dx
		case PlacementLeft:
			d.raw += dx
		case PlacementBottom:
			d.raw -= dy
		case PlacementTop:
			d.raw += dy
		}
		*size = max(d.raw, p.MinSize)
		if p.MaxSize > 0 {
			*size = min(*size, p.MaxSize)
		}
	}
	if !held && d.pressing {
		d.pressing = false
		if p.CollapseThreshold > 0 && d.raw <= p.CollapseThreshold {
			*expanded, *size = false, d.start
		}
	}
}

// panelToggleBtn 绘制分隔条上的折叠/展开按钮，使用 Unicode 箭头符号。
// 按钮在面板 hover、自身 hover/focus 或折叠状态时可见（动画淡入）。
func panelToggleBtn(c *ui.Context, t *ui.Theme, root ui.Element, expanded *bool, p DraggablePanelProps) {
	collapseLabel := orDefaultStr(p.CollapseLabel, "Collapse panel")
	expandLabel := orDefaultStr(p.ExpandLabel, "Expand panel")
	label := collapseLabel
	icon := collapseArrow(p.Placement, true)
	if !*expanded {
		label = expandLabel
		icon = collapseArrow(p.Placement, false)
	}
	offset := float32(-8)
	if !*expanded {
		offset = -16
	}
	b := ui.ButtonBase(c).Label(label).Tooltip(label).Absolute().
		Radius(max(4, t.Radius)).Cursor(ui.CursorPointer).
		Background(t.Surface).Border(1, t.Border)
	switch p.Placement {
	case PlacementLeft:
		b.Right(offset).TopPercent(50).TranslatePercent(0, -50).Size(16, 40)
	case PlacementTop:
		b.Bottom(offset).LeftPercent(50).TranslatePercent(-50, 0).Size(40, 16)
	case PlacementBottom:
		b.Top(offset).LeftPercent(50).TranslatePercent(-50, 0).Size(40, 16)
	default: // PlacementRight
		b.Left(offset).TopPercent(50).TranslatePercent(0, -50).Size(16, 40)
	}
	visible := float32(0)
	if !*expanded || root.Hovered() || b.Hovered() || b.FocusVisible() {
		visible = 1
	}
	b.Opacity(b.AnimateTo("shown", visible, seamFadeAnim))
	glyphColor := t.TextMuted
	if b.Hovered() {
		glyphColor = t.Text
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(14, 14).TextColor(glyphColor)
	})
	if b.Clicked() {
		*expanded = !*expanded
	}
}

// collapseArrow 返回面板边缘方向的 lucide 箭头。
// expanded=true 时箭头指向远离内容（折叠），expanded=false 时指向内容（展开）。
func collapseArrow(pl Placement, expanded bool) *ui.SVG {
	// 折叠：箭头指向面板停靠侧外侧；展开：箭头指向面板内侧。
	toward := map[Placement]func() *ui.SVG{
		PlacementRight: lucide.ChevronRight, PlacementLeft: lucide.ChevronLeft,
		PlacementTop: lucide.ChevronUp, PlacementBottom: lucide.ChevronDown,
	}
	away := map[Placement]func() *ui.SVG{
		PlacementRight: lucide.ChevronLeft, PlacementLeft: lucide.ChevronRight,
		PlacementTop: lucide.ChevronDown, PlacementBottom: lucide.ChevronUp,
	}
	if expanded {
		return toward[pl]()
	}
	return away[pl]()
}
