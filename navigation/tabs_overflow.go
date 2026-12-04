package navigation

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// scrollState 让宿主按钮、原生视口与溢出反馈读取同一份持久状态。
func scrollState(s *state, o Options) *ui.ScrollState {
	if o.ScrollState != nil {
		return o.ScrollState
	}
	return &s.scroll
}

// viewport 将固定插槽留在滚动区外；输入回调仅保存滚动状态，不捕获构建元素。
func viewport(c *ui.Context, s *state, o Options) ui.Element {
	var view ui.Element
	if o.Overflow != Scroll {
		view = ui.Row(c.Key("viewport")).Clip()
		if o.vertical() {
			view.Column()
		}
	} else if o.vertical() {
		view = ui.Scroll(c.Key("viewport"))
	} else {
		view = ui.ScrollHorizontal(c.Key("viewport"))
	}
	view.MinWidth(0).MinHeight(0).AlignItems(ui.Stretch)
	if !o.compactAdd() {
		view.Grow(1)
	}
	if o.vertical() {
		view.AlignSelf(ui.Stretch)
	}
	if o.Overflow == Scroll {
		track := scrollState(s, o)
		view.TrackScroll(track).KeepScrollbars(o.KeepScrollbars)
		if !o.vertical() {
			view.HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind != ui.InputScroll || ev.DX != 0 || ev.DY == 0 || track.MaxX <= 0 {
					return false
				}
				track.ScrollTo(track.X+ev.DY, 0, ui.Smooth)
				return true
			})
		}
	}
	return view
}

// contentBounds 包含自定义最小尺寸超出有界列表的部分；只读取本轮有效句柄。
func contentBounds(list ui.Element, tabs []ui.Element) ui.Rect {
	r := list.LayoutBounds()
	for _, tab := range tabs {
		b := tab.LayoutBounds()
		r.W = max(r.W, b.X+b.W-r.X)
		r.H = max(r.H, b.Y+b.H-r.Y)
	}
	return r
}

// reserveOverflow 让原生滚动容器计算到 Flex 项的溢出范围。MyGo 只用直接子项
// 的尺寸决定滚动范围；列表仍按可见区布局，尾部空白承载其溢出，不改变 Flex 基准。
func reserveOverflow(c *ui.Context, list ui.Element, tabs []ui.Element, o Options) {
	if o.Overflow != Scroll || (o.Justify != Fill && o.TabLayout == nil) {
		return
	}
	bounds, content := list.LayoutBounds(), contentBounds(list, tabs)
	space := ui.Box(c.Key("overflow-extent")).Shrink(0)
	if o.vertical() {
		space.Size(0, max(0, content.H-bounds.H))
	} else {
		space.Size(max(0, content.W-bounds.W), 0)
	}
}

// overflowing 使用当前主轴，不把纵向页签的隐藏项漏掉。
func overflowing(s *state, o Options) bool {
	track := scrollState(s, o)
	if o.vertical() {
		return track.MaxY > .5
	}
	return track.MaxX > .5
}

// sizeChanged 忽略滚动坐标相减产生的浮点舍入误差，防止手动滚动被误判为内容变宽。
func sizeChanged(a, b ui.Rect) bool {
	return math.Abs(float64(a.W-b.W)) > .01 || math.Abs(float64(a.H-b.H)) > .01
}

// updateViewport 只在选择或几何变化时要求滚入，避免用户手动滚动被每帧拉回。
// ScrollIntoView 在布局完成后定位，新增和换行后不会使用上一帧的错误坐标。
func updateViewport(c *ui.Context, s *state, view, list ui.Element, tabs []ui.Element, selected int, o Options) {
	vr, lr := view.LayoutBounds(), contentBounds(list, tabs)
	changed := !s.warm || s.lastSelected != selected || s.lastCount != len(tabs) ||
		sizeChanged(s.lastViewport, vr) || sizeChanged(s.lastContent, lr) || s.lastAxis != o.Placement
	if changed {
		if selected >= 0 && o.Overflow == Scroll {
			tabs[selected].ScrollIntoView(ui.ScrollIntoViewOptions{Animation: &ui.Smooth})
		}
		// 首帧和布局尺寸变化后补一帧，供指示条和更多按钮读取已提交的几何。
		c.Invalidate()
	}
	s.warm, s.lastSelected, s.lastCount = true, selected, len(tabs)
	s.lastViewport, s.lastContent, s.lastAxis = vr, lr, o.Placement
	if o.Overflow != Scroll {
		return
	}
	track := scrollState(s, o)
	offset, limit := track.X, track.MaxX
	if o.vertical() {
		offset, limit = track.Y, track.MaxY
	}
	start, end := offset > .5, offset < limit-.5
	vertical, color, width := o.vertical(), c.Theme().Background, c.Theme().Space(3)
	view.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if start {
			fade := r
			angle := float32(90)
			if vertical {
				fade.H, angle = min(width, r.H/2), 180
			} else {
				fade.W = min(width, r.W/2)
			}
			p.FillGradient(fade, ui.LinearGradient{From: color, To: color.Alpha(0), Angle: angle}, 0)
		}
		if end {
			fade := r
			angle := float32(90)
			if vertical {
				fade.H, angle = min(width, r.H/2), 180
				fade.Y += r.H - fade.H
			} else {
				fade.W = min(width, r.W/2)
				fade.X += r.W - fade.W
			}
			p.FillGradient(fade, ui.LinearGradient{From: color.Alpha(0), To: color, Angle: angle}, 0)
		}
	})
}
