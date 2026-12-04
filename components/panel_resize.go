package components

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Placement 表示 DraggablePanel 停靠的容器边缘，resize 手柄从对面边缘拖拽。
type Placement int

const (
	// PlacementRight 停靠在容器右侧，从左边拖拽调整宽度。
	PlacementRight Placement = iota
	// PlacementLeft 停靠在容器左侧，从右边拖拽调整宽度。
	PlacementLeft
	// PlacementTop 停靠在容器顶部，从下边拖拽调整高度。
	PlacementTop
	// PlacementBottom 停靠在容器底部，从上边拖拽调整高度。
	PlacementBottom
)

// FloatingPlacement 表示 FloatingPanel 锚定的窗口角落。
type FloatingPlacement int

const (
	// FloatingBottomRight 锚定右下角，向左、向上调整大小。
	FloatingBottomRight FloatingPlacement = iota
	// FloatingBottomLeft 锚定左下角。
	FloatingBottomLeft
	// FloatingTopRight 锚定右上角。
	FloatingTopRight
	// FloatingTopLeft 锚定左上角。
	FloatingTopLeft
)

func (pl FloatingPlacement) isTop() bool  { return pl == FloatingTopLeft || pl == FloatingTopRight }
func (pl FloatingPlacement) isLeft() bool { return pl == FloatingTopLeft || pl == FloatingBottomLeft }

// resizeState 跟踪一次面板拖拽手势期间的状态，通过 ui.Local 保存，不跨帧泄漏 Element。
type resizeState struct {
	pressing       bool
	start, raw     float32
	startW, startH float32
	accX, accY     float32
}

// panelResizeAnim 是面板尺寸变化的动画参数（250ms easeOut）。
var panelResizeAnim = ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}

// seamFadeAnim 是分隔条颜色渐变的动画参数（160ms linear-ish）。
var seamFadeAnim = ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}

// edgePosition 把元素定位到 panel 的指定边缘（用于 resize 手柄和分隔条线）。
// offset 是沿边缘法线方向的偏移（负值向外扩展点击区），thickness 是手柄/线条宽度。
func edgePosition(e ui.Element, pl Placement, offset, thickness float32) ui.Element {
	switch pl {
	case PlacementLeft:
		return e.Top(0).Bottom(0).Right(offset).Width(thickness)
	case PlacementTop:
		return e.Left(0).Right(0).Bottom(offset).Height(thickness)
	case PlacementBottom:
		return e.Left(0).Right(0).Top(offset).Height(thickness)
	default: // PlacementRight
		return e.Top(0).Bottom(0).Left(offset).Width(thickness)
	}
}

// panelEdgeDrag 绘制 DraggablePanel 的 resize 手柄并读取拖拽增量。
// 手柄使用 ui.ButtonBase 以支持键盘和焦点；返回 (dx, dy, held)。
func panelEdgeDrag(c *ui.Context, t *ui.Theme, pl Placement, resizeLabel string) (float32, float32, bool) {
	horizontal := pl == PlacementRight || pl == PlacementLeft
	handle := edgePosition(ui.ButtonBase(c).Absolute(), pl, -4, 8).
		Role(ui.RoleSeparator).
		Label(resizeLabel)
	if horizontal {
		handle.Cursor(ui.CursorResizeColumn)
	} else {
		handle.Cursor(ui.CursorResizeRow)
	}
	return handle.Dragged()
}

// panelSeamLine 绘制分隔条线，颜色随 hover/drag 状态渐变。
// root 是 ui.Local 的宿主（提供动画状态），lineColor 是默认静止色。
func panelSeamLine(c *ui.Context, t *ui.Theme, root ui.Element, pl Placement, held, hovered bool, noBorder bool, lineColor ui.Color) {
	seam := lineColor
	if noBorder {
		seam = lineColor.Alpha(0)
	}
	if held {
		seam = t.Accent
	} else if hovered {
		seam = t.Text.Alpha(0.18)
	}
	edgePosition(ui.Box(c).Absolute().IgnoreInput(true), pl, 0, 1).
		Background(root.AnimateColor("seam", seam, seamFadeAnim))
}

// applyPanelResize 更新拖拽期间的面板尺寸，并在手势结束时处理折叠逻辑。
//
// dx, dy, held 来自 panelEdgeDrag；size/expanded 是指向调用方模型的指针。
// d 是 ui.Local 的 resizeState，用于记录手势起始值。
// pl 决定 dx/dy 的符号方向；minSize/maxSize 夹取尺寸。
// collapseThreshold 大于零时，手势结束且 raw <= threshold 则收起并恢复 startSize。
func applyPanelResize(
	dx, dy float32, held bool,
	size *float32, expanded *bool,
	d *resizeState,
	pl Placement,
	minSize, maxSize, collapseThreshold float32,
) {
	if held && !d.pressing {
		d.pressing = true
		d.start = *size
		d.raw = *size
	}
	if held {
		switch pl {
		case PlacementRight:
			d.raw -= dx
		case PlacementLeft:
			d.raw += dx
		case PlacementBottom:
			d.raw -= dy
		case PlacementTop:
			d.raw += dy
		}
		*size = max(d.raw, minSize)
		if maxSize > 0 {
			*size = min(*size, maxSize)
		}
	}
	if !held && d.pressing {
		d.pressing = false
		if collapseThreshold > 0 && d.raw <= collapseThreshold {
			*expanded = false
			*size = d.start
		}
	}
}

// floatEdge 描述 FloatingPanel 的一个可拖拽边缘，供 floatEdgesFor 生成列表使用。
type floatEdge struct {
	left, right, top, bottom bool
}

// floatEdgesFor 根据面板锚定的角落，返回三个可 resize 的浮层边缘（不含锚定侧的两边）。
func floatEdgesFor(pl FloatingPlacement) []floatEdge {
	v, h := floatEdge{top: true}, floatEdge{left: true}
	if pl.isTop() {
		v = floatEdge{bottom: true}
	}
	if pl.isLeft() {
		h = floatEdge{right: true}
	}
	return []floatEdge{
		v,
		h,
		{left: h.left, right: h.right, top: v.top, bottom: v.bottom},
	}
}

// floatHandle 绘制一个 FloatingPanel 的 resize 手柄并返回拖拽增量。
// c 应来自 c.Key(i) 以保证每个边缘拥有独立状态；pl 决定边缘位置。
// t 用于绘制 hover/press 状态的高亮线。
func floatHandle(c *ui.Context, t *ui.Theme, e floatEdge) (float32, float32, bool) {
	h := ui.Box(c).Absolute().ZIndex(1)
	corner := (e.left || e.right) && (e.top || e.bottom)
	switch {
	case corner:
		h.Size(16, 16)
		if e.left {
			h.Left(-5)
		} else {
			h.Right(-5)
		}
		if e.top {
			h.Top(-5)
		} else {
			h.Bottom(-5)
		}
		if e.left == e.top {
			h.Cursor(ui.CursorResizeNWSE)
		} else {
			h.Cursor(ui.CursorResizeNESW)
		}
	case e.top || e.bottom:
		h.Left(16).Right(16).Height(8).Cursor(ui.CursorResizeNS)
		if e.top {
			h.Top(-4)
		} else {
			h.Bottom(-4)
		}
	default: // left or right edge
		h.Top(16).Bottom(16).Width(8).Cursor(ui.CursorResizeEW)
		if e.left {
			h.Left(-4)
		} else {
			h.Right(-4)
		}
	}
	dx, dy, held := h.Dragged()
	if !corner {
		lit := float32(0)
		if held || h.Hovered() {
			lit = 0.55
		}
		alpha := h.AnimateTo("lit", lit, ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.Linear})
		h.Children(func() {
			line := ui.Box(c).Absolute().Radius(999).IgnoreInput(true).Background(t.Accent.Alpha(alpha))
			switch {
			case e.top:
				line.Left(0).Right(0).Top(3).Height(2)
			case e.bottom:
				line.Left(0).Right(0).Bottom(3).Height(2)
			case e.left:
				line.Top(0).Bottom(0).Left(3).Width(2)
			default:
				line.Top(0).Bottom(0).Right(3).Width(2)
			}
		})
	}
	return dx, dy, held
}

// floatResizeState 更新 FloatingPanel 的拖拽尺寸，夹取到 [minW, maxW] x [minH, maxH]。
// 调用方在每次 held 帧调用此函数；手势结束（!held && st.pressing）时清除 pressing。
func floatResizeState(
	dx, dy float32, held bool,
	e floatEdge,
	st *resizeState,
	panelBounds func() (w, h float32),
	minW, minH, maxW, maxH float32,
	onResize func(w, h float32),
) {
	if held {
		if !st.pressing {
			w, h := panelBounds()
			st.pressing = true
			st.startW, st.startH, st.accX, st.accY = w, h, 0, 0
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
		st.raw = clampF(w, minW, max(minW, maxW))
		st.start = clampF(h, minH, max(minH, maxH))
		if onResize != nil {
			onResize(st.raw, st.start)
		}
		return
	}
	if st.pressing {
		st.pressing = false
		st.accX, st.accY = 0, 0
	}
}

// clampF 把 v 夹取到 [lo, hi]，lo > hi 时返回 lo（防御性，不 panic）。
func clampF(v, lo, hi float32) float32 {
	return min(max(v, lo), hi)
}

// orDefault 在 v <= 0 时返回 fallback；用于配置项的默认值处理。
func orDefault(v, fallback float32) float32 {
	if v > 0 {
		return v
	}
	return fallback
}
