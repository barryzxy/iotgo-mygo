package flow

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// screen 是一次 Diagram 构建：画什么、多大、应用要听什么。不持有比构建更长命的东西；Doc、View 与应用状态才持久。
type screen struct {
	props DiagramProps
	doc   *Doc
	view  *View
	// kept 表示 View 是否属应用从而记住适配倍率。为单次构建则无记忆；忘适配的屏会一直要帧重找。
	kept   bool
	zoom   float32
	bg     style.Color
	labels Labels
	links  []drawnLink
	// opts、pal、room、shown 为各部分绘制时读取：应用所求显示、回退色、画布所得框、本构建节点。1.0 屏建一次后各部自行跟随。
	opts  ViewOptions
	pal   Palette
	room  ui.Reader[ui.Size]
	shown map[string]ui.Element
	// zoomed、clock 为屏各部跟随的绘制倍率与时刻，由 settle 每帧定。zoom、now 为指针同款答案，其处理在绑定外无法查询。
	zoomed *ui.Signal[float32]
	clock  *ui.Signal[time.Time]
	now    time.Time
}

func newScreen(props DiagramProps) *screen {
	s := &screen{props: props, doc: props.Doc, view: props.View, kept: props.View != nil}
	s.zoom = 1
	s.labels = withDefaults(props.Labels)
	if s.doc == nil {
		s.doc = &Doc{}
	}
	if s.view == nil {
		s.view = &View{}
	}
	// 屏各部跟随的信号，先于任一子部件构建。
	s.zoomed = ui.NewSignal[float32](1)
	s.clock = ui.NewSignal[time.Time](time.Time{})
	return s
}

// palette 为画面色：调用方传入则用其，否则 theme。
func (s *screen) palette() Palette {
	c := ui.Current()
	if s.props.Palette != nil {
		return *s.props.Palette
	}
	return DefaultPalette(ui.Untrack(c.Theme))
}

// build 布局画面：可滚动画布、单次绘制的管线、其上节点元素、旁侧操作员所需按钮。
func (s *screen) build() ui.Element {
	o := s.props.Options
	s.opts = o
	s.pal = s.palette()
	s.bg = s.pal.Background(s.doc)
	s.shown = map[string]ui.Element{}

	root := ui.Box().Key("diagram").Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip))
	root.Ref(&s.view.keys)
	s.bindKeys(o)
	// 缩放缓动所需帧在屏创建时索要一次，非下部跟相机的部件。
	s.view.chase()
	// 操作员要看设备某部：在其原位滚入视口，而非重建整屏。
	ui.Watch(func() revealMark {
		// 跟随的是计数：请求是应用持有结构体的字段，自身不驱动 UI。
		s.view.tick().Get()
		return revealMark{s.view.reveal, s.view.reveals}
	}, func(at, was revealMark) {
		if at.id == "" || at == was && at.id == "" {
			return
		}
		if el, ok := s.shown[at.id]; ok {
			el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Center})
		}
	})
	// 画布与尺寸信号随屏创建：框供各部跟随；若在子部件内自建会自问尺寸且晚一帧才有。
	root.Children(func() {
		canvas := s.canvas(o)
		s.room = canvas.Size()
		// 在此一次算好帧，下方皆跟随所写：绑定无窗口上下文，不能问时钟也不能量框。
		s.settle()
		canvas.Children(func() { s.buildCanvas() })
		// 按钮与总览浮于画布上，由画布所得框定位。
		ui.Dynamic(func() { s.buildFloats() })
	})
	return root
}

// revealMark 为将节点滚入视口的请求及计数，同一节点问两次听两次。
type revealMark struct {
	id  string
	ask int
}

// canvas 为屏绘制的滚动板，与屏同建，承接平移、缩放与选管指针。
func (s *screen) canvas(o ViewOptions) ui.Element {
	// 用 ScrollBoth 而非 Clip：双边裁剪的容器无可滚内容，其跟踪状态永不动。
	canvas := ui.ScrollView().Style(style.Overflow(style.ScrollBoth), style.Width(style.Fill), style.Height(style.Fill), style.Background(s.bg)).Key("diagram-canvas").
		TrackScroll(s.view.scroll())
	if o.EnableZoom || o.EnablePan || s.props.OnLinkClick != nil {
		canvas = s.follow(canvas, o)
	}
	return canvas
}

// zoomNow 为屏绘制倍率，供跟随的样式、绘制与动画使用。watch 每帧定一次，因绑定无窗口上下文。
func (s *screen) zoomNow() float32 { return s.zoomed.Get() }

// frameMark 为屏一次运行绘制依据：画布框与 View 计数。
type frameMark struct {
	w, h float32
	tick int
}

// settle 为整屏每帧算一次的 watch：由框与相机得绘制倍率，及度量值的时钟。下部跟随其写入。
func (s *screen) settle() {
	ui.Watch(func() frameMark {
		size := s.room.Get()
		return frameMark{size.Width, size.Height, s.view.tick().Get()}
	}, func(at, was frameMark) {
		s.now = ui.Current().Now()
		s.zoom = s.view.setZoom(s.doc, ui.Rect{W: at.w, H: at.h}, s.opts, s.now)
		if s.view.easing() {
			// 倍率来自时钟，展示移动的帧由屏所建循环索要，非在此写下一段。
			s.view.chase()
		}
		s.zoomed.Set(s.zoom)
		s.clock.Set(s.now)
	})
}

// valuesNow 为绘制时 tag 的答复。推送新值的应用经 View.Refresh 声明，从而推进屏各部跟随的计数。
func (s *screen) valuesNow() *values {
	return newData(s.props.Resolver, s.props.Values, s.opts.StaleAfter, s.clock.Get())
}

// buildFloats 为画布上工具栏与总览，供无键盘或窄窗的操作员。
func (s *screen) buildFloats() {
	o := s.opts
	size := s.room.Get()
	avail := ui.Rect{W: size.Width, H: size.Height}
	if o.EnableZoom || o.ShowFitButton || o.EnableHistory {
		s.buildToolbar(s.pal, o)
	}
	if o.EnableMinimap {
		s.buildMinimap(s.pal, avail)
	}
}

// buildCanvas 为画布滚动内容：按 zoom 大小的画面、其下管线、其上按写入顺序的节点。
func (s *screen) buildCanvas() {
	surface := ui.Box().Key("diagram-surface").
		Style(style.Width(func() float32 { return s.doc.Width * s.zoomNow() }), style.Height(func() float32 { return s.doc.Height * s.zoomNow() })).
		Style(style.Overflow(style.Clip)).
		Draw(func(p *ui.Painter, r ui.Rect) { paintGrid(p, r, s.pal, s.zoomNow()) })
	surface.Children(func() {
		pipes := ui.Box().Key("diagram-pipes").Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			s.links = planLinks(s.doc, s.pal, s.valuesNow())
			if paintLinks(p, r, s.zoomNow(), s.pal, s.links, portMarks{on: s.opts.ShowPorts, bg: s.bg}) {
				p.AnimationFrameRate(30)
			}
		})
		if s.props.OnLinkClick != nil {
			// 指针仅在描边管线且无设备部件遮挡处变手形，表示可点管。
			pipes = pipes.Style(style.Cursor(style.CursorPointer)).HitTest(func(x, y float32, r ui.Rect) bool {
				return s.pipeAt(Point{(x - r.X) / s.zoom, (y - r.Y) / s.zoom}) != nil
			})
		}
		// 节点按 id 保留，相机动、值变或选中时只重样式重绘而不重建：保住 Tab 顺序且 hover 不重复上报。
		ui.For(func() []Node {
			s.view.tick().Get()
			return s.doc.VisibleNodes()
		}, func(n Node) string { return n.ID }, func(n Node) { s.buildNode(n) })
	})
}

// enterNode 为指针进入或离开设备部件：变化时应用听一次而非每帧。进入前先报离开者；离开仅当本节点仍被持有时有意义。
func (s *screen) enterNode(n Node, in bool) {
	if in == (s.view.Hovered == n.ID) {
		return
	}
	before := s.view.Hovered
	if in {
		s.view.Hovered = n.ID
	} else {
		s.view.Hovered = ""
	}
	fn := s.props.OnNodeHover
	if fn == nil {
		return
	}
	// 进入时两侧各报一次：先离后入。离开只报自身，即 view 所持有者。
	if in {
		if prev := s.doc.NodeByID(before); prev != nil {
			fn(nodeRefOf(*prev), false)
		}
	}
	if next := s.doc.NodeByID(n.ID); next != nil {
		fn(nodeRefOf(*next), in)
	}
}

// paintGrid 在部件下铺画布格，营造控制室板观感。几笔描线而非位图缓存；仅 palette 给 Grid 上色时才绘制。
func paintGrid(p *ui.Painter, r ui.Rect, pal Palette, zoom float32) {
	if pal.Grid.A == 0 || pal.GridStep <= 0 || zoom <= 0 {
		return
	}
	step := pal.GridStep * zoom
	if step < 2 {
		// 间距不足两 DIP 的线会像一片污而非格，且每笔一格代价过高。
		return
	}
	path := &ui.Path{}
	for x := r.X + step; x < r.X+r.W; x += step {
		path.MoveTo(x, r.Y).LineTo(x, r.Y+r.H)
	}
	for y := r.Y + step; y < r.Y+r.H; y += step {
		path.MoveTo(r.X, y).LineTo(r.X+r.W, y)
	}
	p.StrokePath(path.Cap(ui.ButtCap), max(1, pal.GridLine*zoom), pal.Grid)
}

// follow 为画布自管滚轮、捏合与拖：缩放平移归它，其余交滚动容器。
//
// 抓住画布而非部件的按下才接管移动与释放：据此区分松管与滑过，以及平移结束。
func (s *screen) follow(canvas ui.Element, o ViewOptions) ui.Element {
	fn := s.props.OnLinkClick
	if o.EnableZoom {
		canvas = canvas.OnScroll(func(ev ui.ScrollEvent) bool {
			if ev.Mods&ui.Ctrl == 0 {
				return false
			}
			switch {
			case ev.DY < 0:
				s.view.ZoomBy(1, o)
			case ev.DY > 0:
				s.view.ZoomBy(-1, o)
			}
			return true
		}).OnPinch(func(p ui.Pinch) { s.view.scaleBy(p.Scale, o) })
	}
	return canvas.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 || (!o.EnablePan && fn == nil) || s.nodeAt(s.docAt(ev.X, ev.Y)) {
				// 此处无画布可抓，或指针下部件自答点击。
				return
			}
			here := Point{ev.X, ev.Y}
			s.view.press = &here
			if o.EnablePan {
				s.view.pan = &here
				sc := s.view.scroll()
				s.view.panStart = Point{sc.X(), sc.Y()}
			}
		case ui.PointerCancel:
			s.view.press, s.view.pan = nil, nil
		case ui.PointerRelease:
			press := s.view.press
			s.view.press, s.view.pan = nil, nil
			// 滑移释放是拖动画布结束，而非选中管线。
			if fn == nil || press == nil ||
				pointDist(*press, Point{ev.X, ev.Y}) > clickSlop {
				return
			}
			at := s.docAt(ev.X, ev.Y)
			if l := s.pipeAt(at); l != nil {
				fn(LinkRef{Link: l.link, At: at})
			}
		case ui.PointerMove:
			if !o.EnablePan || s.view.pan == nil {
				return
			}
			s.view.scroll().ScrollTo(
				s.view.panStart.X-(ev.X-s.view.pan.X),
				s.view.panStart.Y-(ev.Y-s.view.pan.Y))
		}
	})
}

// clickSlop 为握管时指针可滑移仍算松管而非松屏的距离。
const clickSlop = 4

// docAt 为画布指针在画面单位中的位置：内容按滚动偏移、按 zoom 缩放绘制。
func (s *screen) docAt(x, y float32) Point {
	sc := s.view.scroll()
	return Point{(x + sc.X()) / s.zoom, (y + sc.Y()) / s.zoom}
}

// pipeAt 为画面单位某处的管线，无则 nil。部件画在管上时算点部件，底下管不应答。
func (s *screen) pipeAt(at Point) *drawnLink {
	i := linkHit(s.links, s.zoom, at.X, at.Y)
	if i < 0 || s.nodeAt(at) {
		return nil
	}
	return &s.links[i]
}

// nodeAt 报告画面单位某点是否在可见部件内。按框计，符号亦按框瞄准；三角形空角属底下绘制物而非三角。
func (s *screen) nodeAt(at Point) bool {
	for _, n := range s.doc.VisibleNodes() {
		if at.X >= n.Box.X && at.X <= n.Box.Right() && at.Y >= n.Box.Y && at.Y <= n.Box.Bottom() {
			return true
		}
	}
	return false
}

// bindKeys 为工具栏按钮的键盘等价，供键盘操作员：加减缩放、0 适配、Cmd-Z 撤销、Cmd-Shift-Z/Cmd-Y 重做。
// Tab/Enter 不绑定：节点轮流聚焦，Enter 同按。方向键归外层滚动容器。
//
// 绑定在屏自身句柄下而非窗口，故他处输入不进屏快捷键，仅焦点在内时生效。
func (s *screen) bindKeys(o ViewOptions) {
	zoom := func(dir float32) {
		if o.EnableZoom {
			s.view.ZoomBy(dir, o)
		}
	}
	s.view.keys.OnShortcut(0, ui.KeyEqual, func() { zoom(1) })
	s.view.keys.OnShortcut(ui.Shift, ui.KeyEqual, func() { zoom(1) })
	s.view.keys.OnShortcut(0, ui.KeyMinus, func() { zoom(-1) })
	s.view.keys.OnShortcut(0, ui.Key0, s.view.Fit)
	if o.EnableHistory {
		s.view.keys.OnShortcut(ui.Cmd, ui.KeyZ, func() { s.roll(true) })
		s.view.keys.OnShortcut(ui.Cmd|ui.Shift, ui.KeyZ, func() { s.roll(false) })
		s.view.keys.OnShortcut(ui.Cmd, ui.KeyY, func() { s.roll(false) })
	}
}

// roll 将画面状态后退或前进一步并通知应用。无可退则不动但键仍被吃掉，正是按键者要确认的。
func (s *screen) roll(back bool) {
	moved := s.doc.Undo()
	if !back {
		moved = s.doc.Redo()
	}
	if moved && s.props.Change != nil {
		s.props.Change()
	}
}

// buildToolbar 在画布上浮动缩放与历史步进按钮，供无键盘操作员。自绘方钮而非借 widget：屏在组件层下。
func (s *screen) buildToolbar(pal Palette, o ViewOptions) {
	ui.Row().Key("diagram-toolbar").Style(style.Position(style.Absolute), style.Right(10), style.Bottom(10), style.Gap(4), style.Align(style.Center)).Children(func() {
		if o.EnableZoom {
			controlBtn("\u2212", s.labels.ZoomOut, func() { s.view.ZoomBy(-1, o) })
			controlBtn("+", s.labels.ZoomIn, func() { s.view.ZoomBy(1, o) })
		}
		if o.ShowFitButton {
			controlBtn("\u229a", s.labels.Fit, func() { s.view.Fit() })
		}
		if o.EnableHistory {
			controlBtn("\u21a9", s.labels.Undo, func() { s.roll(true) })
			controlBtn("\u21aa", s.labels.Redo, func() { s.roll(false) })
		}
	})
}
