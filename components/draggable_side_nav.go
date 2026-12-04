package components

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
)

// SideNavState 传给 DraggableSideNav 的 body 函数，描述当前导航显示状态。
type SideNavState struct {
	// Expanded 为 true 时构建展开内容：从开始展开起为 true，直到收起动画 Collapse 到达 1 才变 false。
	Expanded bool
	// Collapse 从 0（完全展开）到 1（完全折叠），拖拽时同步变化。
	// 传给 List/Nav 内容用于文字渐隐和图标居中。
	Collapse float32
	// RailWidth 是折叠状态下的内容宽度（不含边框）。
	RailWidth float32
}

// DraggableSideNavProps 配置侧边导航栏的行为。
type DraggableSideNavProps struct {
	// Header 在导航主体上方绘制内容，接受 SideNavState。
	Header func(nav SideNavState)
	// Footer 在导航主体下方绘制内容，接受 SideNavState。
	Footer func(nav SideNavState)
	// Right 为 true 时侧栏位于容器右侧，从左边缘拖拽调整。
	Right bool
	// MinWidth 是折叠时的 rail 宽度和拖拽最小宽度；0 使用默认 64 DIPs。
	MinWidth float32
	// MaxWidth 限制拖拽可获得的最大宽度；0 表示无上限。
	MaxWidth float32
	// NoExpand 禁用折叠：不显示 handle，拖拽只改变宽度。
	NoExpand bool
	// NoResize 隐藏 resize 分隔条。
	NoResize bool
	// NoBorder 不绘制内边缘边框线。
	NoBorder bool
	// NoHandle 隐藏折叠/展开 handle。
	NoHandle bool
	// ShowHandleWhenCollapsed 折叠时也显示 handle（不只在 hover 时）。
	ShowHandleWhenCollapsed bool
	// HighlightHandle hover 时以 accent 色高亮 resize 分隔条。
	HighlightHandle bool
	// Background 是侧栏背景色；零值时使用 t.Background。
	Background ui.Color
	// ResizeLabel 是 resize 手柄的无障碍名。
	ResizeLabel string
	// CollapseLabel 是折叠按钮的无障碍名。
	CollapseLabel string
	// ExpandLabel 是展开按钮的无障碍名。
	ExpandLabel string
}

// sideNavDragState 跟踪一次侧栏拖拽手势，通过 ui.Local 保存。
type sideNavDragState struct {
	pressing bool
	raw      float32
}

// sideNavResizeAnim 是侧栏尺寸变化的动画（300ms，弹性 easeOut）。
var sideNavResizeAnim = ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}

// sideNavFadeAnim 是侧栏 opacity 变化的动画（250ms，弹性 easeOut）。
var sideNavFadeAnim = ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}

const (
	sideNavMinDefault = float32(64)
	sideNavExpDefault = float32(280)
)

// DraggableSideNav 绘制应用侧边导航栏，*width 为展开宽度（0 时默认 280），*expanded 控制折叠状态。
//
// 折叠时保留 MinWidth 宽的图标 rail；展开时恢复到 *width。
// 拖拽内边缘调整宽度；handle（内边缘的小按钮）切换折叠/展开。
// 拖拽结束时，宽度 < railWidth + (展开宽度-railWidth)/3 则折叠，否则保留新宽度。
//
// body 接收 SideNavState，根据 Collapse 和 Expanded 渲染不同内容。
// 调用前需 c.Key("draggable-side-nav") 给予稳定身份。
func DraggableSideNav(
	c *ui.Context,
	width *float32,
	expanded *bool,
	p DraggableSideNavProps,
	body func(nav SideNavState),
) ui.Element {
	if width == nil || expanded == nil {
		panic("components.DraggableSideNav: width and expanded must not be nil")
	}
	t := c.Theme()
	if *width <= 0 {
		*width = sideNavExpDefault
	}
	minW := orDefault(p.MinWidth, sideNavMinDefault)
	bg := p.Background
	if bg == (ui.Color{}) {
		bg = t.Background
	}
	root := ui.Box(c).Shrink(0).AlignSelf(ui.Stretch).ZIndex(1)
	drag := ui.Local(root, "sidenav-drag", func() sideNavDragState { return sideNavDragState{} })
	border := float32(0)
	if !p.NoBorder {
		border = 1
	}
	collapse := sideNavCollapseAnim(root, drag, *width, *expanded, minW, p)
	shown := *expanded || (!drag.pressing && collapse < 1)
	nav := SideNavState{Expanded: shown, RailWidth: minW - border, Collapse: collapse}

	var dx, contentW float32
	var held bool
	var content ui.Element
	root.Children(func() {
		frame := ui.Row(c).Fill().Clip().Background(bg)
		if !p.NoBorder {
			if p.Right {
				frame.BorderWidth(0, 0, 0, 1)
			} else {
				frame.BorderWidth(0, 1, 0, 0)
			}
			frame.BorderColor(t.Border)
		}
		frame.Children(func() {
			// 内容保持展开/折叠状态对应宽度，裁剪而非挤压，避免窄化时文字换行。
			content = ui.Column(c).AlignSelf(ui.Stretch)
			switch {
			case drag.pressing:
				content.Grow(1)
			case shown:
				contentW = *width - border
			default:
				contentW = minW - border
			}
			if contentW > 0 {
				content.Width(contentW)
			}
			content.Children(func() {
				if p.Header != nil {
					ui.Column(c).Shrink(0).Children(func() { p.Header(nav) })
				}
				ui.Scroll(c).Grow(1).Basis(0).Children(func() { body(nav) })
				if p.Footer != nil {
					ui.Column(c).Shrink(0).Children(func() { p.Footer(nav) })
				}
			})
		})
		if !p.NoResize {
			dx, held = sideNavSeam(c, t, root, p)
		}
		if !p.NoHandle && !p.NoExpand {
			sideNavHandle(c, t, root, expanded, bg, p)
		}
	})

	if p.Right {
		dx = -dx
	}
	applySideNavResize(dx, held, width, expanded, drag, minW, p)

	target := minW
	if *expanded {
		target = *width
	}
	var current float32
	if drag.pressing {
		current = root.Jump("width", clampSideNav(drag.raw, minW, p.MaxWidth))
	} else {
		current = root.AnimateTo("width", target, sideNavResizeAnim)
	}
	// 右侧侧栏内容向左偏移（裁剪在 frame 内，不用 Margin 影响 flex 尺寸）。
	if p.Right && contentW > 0 {
		content.Margin(0, 0, 0, min(0, current-border-contentW))
	}
	return root.Width(current)
}

// sideNavCollapseAnim 返回当前折叠进度（0=展开，1=折叠），通过 AnimateTo/Jump 保持平滑。
func sideNavCollapseAnim(root ui.Element, d *sideNavDragState, width float32, expanded bool, minW float32, p DraggableSideNavProps) float32 {
	if d.pressing {
		w := clampSideNav(d.raw, minW, p.MaxWidth)
		return root.Jump("collapse", clampF(1-(w-minW)/max(width-minW, 1), 0, 1))
	}
	target := float32(1)
	if expanded {
		target = 0
	}
	return root.AnimateTo("collapse", target, sideNavResizeAnim)
}

// clampSideNav 把宽度夹取到 [minW, maxW]；maxW=0 时不设上限。
func clampSideNav(v, minW, maxW float32) float32 {
	v = max(v, minW)
	if maxW > 0 {
		v = min(v, maxW)
	}
	return v
}

// applySideNavResize 处理拖拽更新，在拖拽结束时决定是否折叠或保存新宽度。
func applySideNavResize(dx float32, held bool, width *float32, expanded *bool, d *sideNavDragState, minW float32, p DraggableSideNavProps) {
	if held && !d.pressing {
		d.pressing = true
		d.raw = minW
		if *expanded {
			d.raw = *width
		}
	}
	if held {
		d.raw += dx
		return
	}
	if !d.pressing {
		return
	}
	d.pressing = false
	w := clampSideNav(d.raw, minW, p.MaxWidth)
	if p.NoExpand {
		*width = w
		return
	}
	threshold := minW + (*width-minW)/3
	switch {
	case d.raw <= minW || d.raw < threshold:
		*expanded = false
	default:
		*expanded, *width = true, w
	}
}

// sideNavSeam 绘制侧栏 resize 手柄（8 DIP 宽的绝对定位区），返回 (dx, held)。
func sideNavSeam(c *ui.Context, t *ui.Theme, root ui.Element, p DraggableSideNavProps) (float32, bool) {
	seam := ui.ButtonBase(c).Absolute().Top(0).Bottom(0).Width(8).
		Role(ui.RoleSeparator).Label(orDefaultStr(p.ResizeLabel, "Resize navigation")).
		Cursor(ui.CursorResizeColumn)
	if p.Right {
		seam.Left(-4)
	} else {
		seam.Right(-4)
	}
	dx, _, held := seam.Dragged()
	line, thick := ui.Color{}, float32(2)
	if p.HighlightHandle {
		switch {
		case held:
			line = t.Accent
		case seam.Hovered():
			line, thick = t.Accent, 3
		}
	}
	color := root.AnimateColor("seam", line, sideNavFadeAnim)
	seam.Children(func() {
		ui.Box(c).Absolute().Top(0).Bottom(0).Left((8 - thick) / 2).Width(thick).
			IgnoreInput(true).Background(color)
	})
	return dx, held
}

// sideNavHandle 绘制侧栏内边缘的折叠/展开按钮，使用 lucide 箭头。
func sideNavHandle(c *ui.Context, t *ui.Theme, root ui.Element, expanded *bool, bg ui.Color, p DraggableSideNavProps) {
	collapseLabel := orDefaultStr(p.CollapseLabel, "Collapse navigation")
	expandLabel := orDefaultStr(p.ExpandLabel, "Expand navigation")
	label := collapseLabel
	icon := lucide.ChevronLeft()
	if p.Right {
		icon = lucide.ChevronRight()
	}
	if !*expanded {
		label = expandLabel
		if p.Right {
			icon = lucide.ChevronLeft()
		} else {
			icon = lucide.ChevronRight()
		}
	}
	b := ui.ButtonBase(c).Label(label).Tooltip(label).Absolute().
		TopPercent(50).TranslatePercent(0, -50).Size(16, 54).
		Background(bg).BorderColor(t.Border).Cursor(ui.CursorPointer).ZIndex(50)
	if p.Right {
		b.Left(-15).Radius(max(4, t.Radius), 0, 0, max(4, t.Radius)).BorderWidth(1, 0, 1, 1)
	} else {
		b.Right(-15).Radius(0, max(4, t.Radius), max(4, t.Radius), 0).BorderWidth(1, 1, 1, 0)
	}
	visible := float32(0)
	if root.Hovered() || b.Hovered() || b.FocusVisible() || (!*expanded && p.ShowHandleWhenCollapsed) {
		visible = 1
	}
	b.Opacity(b.AnimateTo("shown", visible, sideNavFadeAnim))
	glyphColor := t.TextMuted
	switch {
	case b.Pressed():
		glyphColor = t.Text
		b.Scale(0.95, 0.95)
	case b.Hovered():
		glyphColor = t.Text
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(14, 14).TextColor(glyphColor)
	})
	if b.Clicked() {
		*expanded = !*expanded
	}
}
