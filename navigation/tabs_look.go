package navigation

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// scale 保留主题的尺寸体系，Small/Large 只按比例调整。
func (o Options) scale() float32 {
	switch o.Size {
	case Small:
		return .85
	case Large:
		return 1.2
	default:
		return 1
	}
}

// paintTab 在构建轮读取交互状态，绘制重放时不再解引用旧元素。
func paintTab(c *ui.Context, tab ui.Element, active bool, o Options) {
	t := c.Theme()
	color := t.TextMuted
	background := ui.Color{}
	if active {
		color = t.Text
		if o.Type == Line || o.Type == Bar {
			color = t.Accent
		}
	}
	if tab.Hovered() {
		background = t.Text.Alpha(.05)
	}
	if tab.Pressed() {
		background = t.Text.Alpha(.1)
	}
	if o.Type == Card {
		tab.Border(1, t.Border)
		if active {
			background = t.Surface
			tab.Border(1, t.Accent)
		}
	}
	if active && (o.NoSlide || o.Overflow == Wrap) {
		switch o.Type {
		case Segment:
			background = t.Surface
		case Highlight:
			background = t.Text.Alpha(.08)
		}
	}
	tab.Background(background).TextColor(color)
	if active && (o.NoSlide || o.Overflow == Wrap) && (o.Type == Line || o.Type == Bar) {
		placement, ink, thickness := o.Placement, t.Accent, t.Space(.5)
		tab.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Fill(edge(r, placement, thickness), ink, thickness/2) })
	}
}

// paintIndicator 的闭包仅携带值；滑动计算和几何读取都发生在有效构建轮。
func paintIndicator(c *ui.Context, list, active ui.Element, o Options) {
	if o.Type == Card || o.NoSlide || o.Overflow == Wrap {
		return
	}
	lr, ar := list.LayoutBounds(), active.LayoutBounds()
	if ar.W <= 0 || ar.H <= 0 || lr.W <= 0 || lr.H <= 0 {
		return
	}
	duration := 180 * time.Millisecond
	x := list.Animate("indicator-x", ar.X-lr.X, duration)
	y := list.Animate("indicator-y", ar.Y-lr.Y, duration)
	w := list.Animate("indicator-w", ar.W, duration)
	h := list.Animate("indicator-h", ar.H, duration)
	t := c.Theme()
	ink, radius := t.Text.Alpha(.08), t.Radius
	if o.Type == Segment {
		ink = t.Surface
	}
	if o.Type == Line || o.Type == Bar {
		ink = t.Accent
		placement, thickness, inset := o.Placement, t.Space(.5), float32(0)
		if o.Type == Bar {
			inset = t.Space(2)
		}
		list.DrawOver(func(p *ui.Painter, r ui.Rect) {
			bar := edge(ui.Rect{X: r.X + x, Y: r.Y + y, W: w, H: h}, placement, thickness)
			if placement == Left || placement == Right {
				bar.Y += inset
				bar.H = max(0, bar.H-2*inset)
			} else {
				bar.X += inset
				bar.W = max(0, bar.W-2*inset)
			}
			p.Fill(bar, ink, thickness/2)
		})
		return
	}
	list.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X + x, Y: r.Y + y, W: w, H: h}, ink, radius)
	})
}

// edge 按内容所在方向放置指示线，左右页签不沿用底部下划线。
func edge(r ui.Rect, placement Placement, thickness float32) ui.Rect {
	switch placement {
	case Bottom:
		r.H = thickness
	case Left:
		r.X += r.W - thickness
		r.W = thickness
	case Right:
		r.W = thickness
	default:
		r.Y += r.H - thickness
		r.H = thickness
	}
	return r
}

// placeClose 在本轮把独立按钮放到页签占位上；绘图及输入回调不保存元素。
// 坐标相对列表，滚动时按钮与页签一起移动，不向窗口边缘吸附。
func placeClose(c *ui.Context, button, slot, list ui.Element) {
	r, parent, previous := slot.LayoutBounds(), list.LayoutBounds(), button.LayoutBounds()
	button.Absolute().Left(r.X - parent.X).Top(r.Y - parent.Y).Hidden(r.W <= 0 || r.H <= 0)
	if r != previous {
		c.Invalidate()
	}
}

type symbol uint8

const (
	closeSymbol symbol = iota
	addSymbol
	moreSymbol
)

// operationSize 统一关闭占位和操作按钮的命中尺寸，随主题与组件尺寸缩放。
func operationSize(c *ui.Context, o Options) float32 { return c.Theme().Space(6) * o.scale() }

// operation 保留原生按钮行为，默认图形不依赖字体字形或任何图标包。
func operation(c *ui.Context, button ui.Element, mark symbol, label string, o Options) {
	t := c.Theme()
	size, ink := operationSize(c, o), t.TextMuted
	button.Size(size, size).Shrink(0).Radius(t.Radius).Label(label).Tooltip(label)
	if button.Hovered() {
		button.Background(t.Text.Alpha(.08))
	}
	if button.Pressed() {
		button.Background(t.Text.Alpha(.15))
	}
	button.Draw(func(p *ui.Painter, r ui.Rect) {
		x, y := r.X+r.W/2, r.Y+r.H/2
		d, stroke := min(r.W, r.H)*.25, max(1, size/16)
		switch mark {
		case closeSymbol:
			// 旋转十字的外接宽高会缩小，补偿后与加号具有相同的视觉尺寸和线宽。
			d = d*math.Sqrt2 - stroke/2
			// pinned MyGo 的 Line 只画轴向线段，旋转十字才能得到真正的叉号。
			p.Transform(ui.Rotation(45), x, y, func() {
				p.Line(x-d, y, x+d, y, stroke, ink)
				p.Line(x, y-d, x, y+d, stroke, ink)
			})
		case addSymbol:
			p.Line(x-d, y, x+d, y, stroke, ink)
			p.Line(x, y-d, x, y+d, stroke, ink)
		case moreSymbol:
			for i := -1; i <= 1; i++ {
				p.Fill(ui.Rect{X: x + float32(i)*d - stroke/2, Y: y - stroke/2, W: stroke, H: stroke}, ink, stroke/2)
			}
		}
	})
}
