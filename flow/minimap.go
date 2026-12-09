package flow

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 画面旁浮动的总览：可长可宽、离画布边的距离、以及所框视口的线宽。
// 边距与工具栏一致，两角对齐。
const (
	minimapWide = 180
	minimapTall = 110
	minimapEdge = 10
	minimapLine = 1
)

// minimapScale 是整屏缩入绘制框的比例；无可画内容则为零。
func minimapScale(d *Doc, wide, tall float32) float32 {
	if d.Width <= 0 || d.Height <= 0 || wide <= 0 || tall <= 0 {
		return 0
	}
	return min(wide/d.Width, tall/d.Height)
}

// windowBox 是画布所握画面片段：滚动量与此 zoom 下一帧占多大。限制在画面内，
// 因宽于板的画布只能显全板。
func windowBox(d *Doc, scrolledX, scrolledY float32, avail ui.Rect, zoom float32) Box {
	if zoom <= 0 || avail.W <= 0 || avail.H <= 0 {
		return Box{}
	}
	w := min(avail.W/zoom, d.Width)
	h := min(avail.H/zoom, d.Height)
	return Box{
		X: min(max(scrolledX/zoom, 0), d.Width-w),
		Y: min(max(scrolledY/zoom, 0), d.Height-h),
		W: w,
		H: h,
	}
}

// scrollFor 为使画面上某点居中画布须滚动的距离。负请求无答：容器会拒绝，按近端应落那里。
func scrollFor(at Point, avail ui.Rect, zoom float32) (x, y float32) {
	if zoom <= 0 {
		return 0, 0
	}
	return max(0, at.X*zoom-avail.W/2), max(0, at.Y*zoom-avail.H/2)
}

// paintMinimap 缩小绘制画面：每可见部分一块，选中项用 accent，画布所框视口叠于其上。
func paintMinimap(p *ui.Painter, r ui.Rect, d *Doc, scale float32, win Box, pal Palette, chosen string) {
	for _, n := range d.VisibleNodes() {
		box := ui.Rect{
			X: r.X + n.Box.X*scale, Y: r.Y + n.Box.Y*scale,
			W: max(1, n.Box.W*scale), H: max(1, n.Box.H*scale),
		}
		col := pal.TextMuted.Alpha(0.55)
		if n.ID == chosen {
			col = pal.Accent
		}
		p.Fill(box, col, 1)
	}
	if win.W <= 0 || win.H <= 0 {
		return
	}
	// 框用 accent，图上仅剩的醒目色：块已 muted，卡片是节点面，更深会读成卡片框。
	p.Border(ui.Rect{
		X: r.X + win.X*scale, Y: r.Y + win.Y*scale,
		W: win.W * scale, H: win.H * scale,
	}, pal.Accent, minimapLine, 1)
}

// buildMinimap 在画布远离工具栏的角浮动整屏：放大后需知在板哪一段，且能摸到另一段而无需找滚轮。
func (s *screen) buildMinimap(pal Palette, avail ui.Rect) {
	scale := minimapScale(s.doc, minimapWide, minimapTall)
	if scale <= 0 {
		return
	}
	sc := s.view.scroll()
	// 地图一元素与屏同寿，画布动则重绘：重建会从横跨的拖拽中夺走指针握持。
	var win Box
	el := ui.Box().Key("diagram-minimap").Style(style.Position(style.Absolute), style.Left(minimapEdge), style.Bottom(minimapEdge), style.Radius(4), style.Background(pal.NodeFill), style.BorderWidth(1), style.BorderColor(pal.NodeBorder), style.Cursor(style.CursorPointer)).Style(style.Width(s.doc.Width*scale), style.Height(s.doc.Height*scale)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			paintMinimap(p, r, s.doc, scale, win, pal, s.view.Selected)
		}).
		Role(ui.RoleImage).Label(s.labels.Minimap).
		OnPointer(func(ev ui.PointerEvent) { s.overview(scale, avail, ev) })
	// 在此跟随滚动并重绘框，使框随操作员拖动画布而移动。
	ui.Effect(func() {
		at := windowBox(s.doc, sc.X(), sc.Y(), avail, s.zoomed.Get())
		if at == win {
			return
		}
		win = at
		el.Repaint()
	})
}

// overview 为按地图：落点处画布跳转；按住拖拽则框随指针。无按移动的划过不滚动。
func (s *screen) overview(scale float32, avail ui.Rect, ev ui.PointerEvent) {
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			return
		}
		s.view.look = true
		// 抓住总览即移整画布，故只在按下时响一次，而非拖拽每步。
		sound.Play(sound.Swipe)
	case ui.PointerRelease, ui.PointerCancel:
		if !s.view.look {
			return
		}
		s.view.look = false
	case ui.PointerMove:
		if !s.view.look {
			return
		}
	default:
		return
	}
	if scale <= 0 {
		return
	}
	at := Point{ev.X / scale, ev.Y / scale}
	x, y := scrollFor(at, avail, s.zoom)
	s.view.scroll().ScrollTo(x, y)
}
