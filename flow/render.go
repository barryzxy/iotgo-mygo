package flow

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// screen is a Diagram for one build: what to draw, how large, and what the
// app asked to be told back. It holds nothing that outlives the build; the
// Doc, the View and the app's own state do.
type screen struct {
	props DiagramProps
	doc   *Doc
	view  *View
	// kept says whether the View is the app's, and so remembers the size
	// that fits. One made for a build remembers nothing, and a screen that
	// forgot its fit would keep asking for frames to find it again.
	kept   bool
	zoom   float32
	bg     style.Color
	labels Labels
	links  []drawnLink
	// opts, pal, room and shown are what the screen's parts read as they are
	// drawn: what the app asked to be shown, the colors fallen back on, the
	// box the canvas was given, and the nodes standing this build. A 1.0
	// screen is made once and its parts then follow these by themselves.
	opts  ViewOptions
	pal   Palette
	room  ui.Reader[ui.Size]
	shown map[string]ui.Element
	// zoomed and clock are what the parts of the screen follow: the factor
	// drawn and the moment it was drawn at, settled once a frame by settle.
	// zoom and now are the same answers for the pointer, whose handlers run
	// outside a binding and cannot ask.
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
	// What the parts of the screen follow, made before any of them is built.
	s.zoomed = ui.NewSignal[float32](1)
	s.clock = ui.NewSignal[time.Time](time.Time{})
	return s
}

// palette is the screen's colors: the caller's when it brought them, the
// theme's otherwise.
func (s *screen) palette() Palette {
	c := ui.Current()
	if s.props.Palette != nil {
		return *s.props.Palette
	}
	return DefaultPalette(c.Theme())
}

// build lays the screen out: a canvas that scrolls, the pipes in one paint
// over it, the nodes as elements on top, and the buttons an operator may
// need beside them.
func (s *screen) build() ui.Element {
	o := s.props.Options
	s.opts = o
	s.pal = s.palette()
	s.bg = s.pal.Background(s.doc)
	s.shown = map[string]ui.Element{}

	root := ui.Box().Key("diagram").Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip))
	root.Ref(&s.view.keys)
	s.bindKeys(o)
	// The frames a zoom easing needs are asked for once, as the screen is
	// made, and not by the parts below, which follow the camera as it moves.
	s.view.chase()
	// An operator asked to see a part of the plant: it is brought into view
	// where it stands, rather than by the screen being made again.
	ui.Watch(func() revealMark {
		// The count is what is followed: an ask is a field of a struct the
		// app holds, which moves nothing on its own.
		s.view.tick().Get()
		return revealMark{s.view.reveal, s.view.reveals}
	}, func(at, was revealMark) {
		if at.id == "" || at == was && at.id == "" {
			return
		}
		if el, ok := s.shown[at.id]; ok {
			// TODO(mygo 1.0): ScrollIntoViewOptions has one Align for both axes in 1.0 (zero: as little as shows it): Inline was left out
			el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Center})
		}
	})
	// The canvas and its box are made with the screen: the box is what its
	// parts follow, and one made among them would ask its size of itself,
	// each asking bringing an element whose size only arrives a frame later.
	root.Children(func() {
		canvas := s.canvas(o)
		s.room = canvas.Size()
		// The frame is worked out here, once, and everything below follows
		// what it writes: a binding is run without the window's context and
		// can neither ask the clock nor measure the box.
		s.settle()
		canvas.Children(func() { s.buildCanvas() })
		// The buttons and the overview float over the canvas, and are placed
		// by the box the canvas was given.
		ui.Dynamic(func() { s.buildFloats() })
	})
	return root
}

// revealMark is an ask to bring a node into view, with the count of
// the asks made, so the same node asked twice is heard twice.
type revealMark struct {
	id  string
	ask int
}

// canvas is the scrolling board the screen draws on, made once with it, and
// given the pointer that pans it, zooms it and chooses a pipe.
func (s *screen) canvas(o ViewOptions) ui.Element {
	// ScrollBoth rather than Clip: a scroll container that clips its content
	// at both edges has nothing to scroll, and the state it tracks would
	// never move.
	canvas := ui.ScrollView().Style(style.Overflow(style.ScrollBoth), style.Width(style.Fill), style.Height(style.Fill), style.Background(s.bg)).Key("diagram-canvas").
		TrackScroll(s.view.scroll())
	if o.EnableZoom || o.EnablePan || s.props.OnLinkClick != nil {
		canvas = s.follow(canvas, o)
	}
	return canvas
}

// zoomNow is the factor the screen draws at, for the styles,
// the paints and the runs that follow it. A watch settles it once
// a frame, because a binding runs without the window's context and
// can neither ask the clock nor measure the box.
func (s *screen) zoomNow() float32 { return s.zoomed.Get() }

// frameMark is what a run of the screen is drawn from: the box
// the canvas was given and the count the View keeps.
type frameMark struct {
	w, h float32
	tick int
}

// settle is the watch that works the frame out once for the whole screen: the
// factor to draw at, from the box and the camera, and the clock the
// values are measured against. What it writes is what the parts below
// follow.
func (s *screen) settle() {
	ui.Watch(func() frameMark {
		size := s.room.Get()
		return frameMark{size.Width, size.Height, s.view.tick().Get()}
	}, func(at, was frameMark) {
		s.now = ui.Current().Now()
		s.zoom = s.view.setZoom(s.doc, ui.Rect{W: at.w, H: at.h}, s.opts, s.now)
		if s.view.easing() {
			// The factor comes from the clock, so the frames that show it
			// moving are asked for by the loop the screen made rather than by
			// writing the next one here.
			s.view.chase()
		}
		s.zoomed.Set(s.zoom)
		s.clock.Set(s.now)
	})
}

// valuesNow is what the tags answer as the screen is drawn. An app that
// pushed new values says so through View.Refresh, which moves the count
// every part of the screen follows.
func (s *screen) valuesNow() *values {
	return newData(s.props.Resolver, s.props.Values, s.opts.StaleAfter, s.clock.Get())
}

// buildFloats is the toolbar and the overview over the canvas, for a screen
// whose operator has neither a keyboard nor a wide window.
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

// buildCanvas is what the canvas scrolls: a surface the size of the screen
// drawn at this zoom, the pipes under everything on it, and the nodes over
// them, in the order the screen wrote them.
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
			// The pointer says what it is over by turning into a hand only
			// where a pipe is stroked and no part of the plant covers it.
			pipes = pipes.Style(style.Cursor(style.CursorPointer)).HitTest(func(x, y float32, r ui.Rect) bool {
				return s.pipeAt(Point{(x - r.X) / s.zoom, (y - r.Y) / s.zoom}) != nil
			})
		}
		// The nodes are kept under their own ids, so a camera that moved, a
		// value that changed or a part of the plant chosen restyles and
		// repaints what stands rather than makes it again: that is what keeps
		// an operator's place in the Tab order, and keeps the pointer's hover
		// from being said twice.
		ui.For(func() []Node {
			s.view.tick().Get()
			return s.doc.VisibleNodes()
		}, func(n Node) string { return n.ID }, func(n Node) { s.buildNode(n) })
	})
}

// enterNode is the pointer coming onto a part of the plant or leaving it: the
// app hears of it once, as it changes, rather than every frame the pointer
// rests there. What comes in is told before what it left goes out, so leaving
// only says anything while this node is still the one held.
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
	// Coming onto a node says both sides once: what the pointer left goes out
	// first, and this one comes in. Leaving one says only it, which is the
	// node the view was holding.
	if in {
		if prev := s.doc.NodeByID(before); prev != nil {
			fn(nodeRefOf(*prev), false)
		}
	}
	if next := s.doc.NodeByID(n.ID); next != nil {
		fn(nodeRefOf(*next), in)
	}
}

// paintGrid tiles the canvas behind its parts, for a screen whose author
// asks for the look of a control room's board. It is a few strokes rather
// than a cached bitmap: the pattern is lines,
// and it runs at all only when a
// palette gives the shading a color.
func paintGrid(p *ui.Painter, r ui.Rect, pal Palette, zoom float32) {
	if pal.Grid.A == 0 || pal.GridStep <= 0 || zoom <= 0 {
		return
	}
	step := pal.GridStep * zoom
	if step < 2 {
		// Lines closer than two DIPs would read as a wash rather than as
		// a grid, and would cost a stroke apiece to say it.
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

// follow is the canvas's own take on the wheel, the pinch and the drag:
// what it zooms or pans is its business, and everything else is left to the
// scroll container, which knows how to scroll itself.
//
// A press that holds the canvas rather than a part of the plant is taken,
// which is what brings the moves and the
// release back to it: that is how a
// pipe is known to have been let go
// of rather than dragged past, and how a
// pan knows it is over.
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
				// There is nothing for the canvas to hold here, or the part
				// under the pointer is what the operator aimed at and answers
				// for its own click.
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
			// A release that strayed is the end of a drag rather than an
			// operator saying which line they meant.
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

// clickSlop is how far the pointer may stray while it holds a pipe and still
// be said to have let go of that pipe
// rather than of the screen as a whole.
const clickSlop = 4

// docAt is the place in the screen's own units where the canvas's pointer
// is: its content is drawn shifted by however far the canvas was scrolled
// and sized by however far it was zoomed.
func (s *screen) docAt(x, y float32) Point {
	sc := s.view.scroll()
	return Point{(x + sc.X()) / s.zoom, (y + sc.Y()) / s.zoom}
}

// pipeAt is the pipe drawn at a place
// in the screen's own units, or nil for
// none. A part of the plant painted over
// a pipe is what an operator aims at,
// so the pipe under it says nothing.
func (s *screen) pipeAt(at Point) *drawnLink {
	i := linkHit(s.links, s.zoom, at.X, at.Y)
	if i < 0 || s.nodeAt(at) {
		return nil
	}
	return &s.links[i]
}

// nodeAt says whether a place in the screen's own units lies within a part
// the screen shows. Its box is what counts, as a symbol's box is what an
// operator aims at; the corner a triangle leaves empty belongs to what is
// drawn there rather than to the triangle.
func (s *screen) nodeAt(at Point) bool {
	for _, n := range s.doc.VisibleNodes() {
		if at.X >= n.Box.X && at.X <= n.Box.Right() && at.Y >= n.Box.Y && at.Y <= n.Box.Bottom() {
			return true
		}
	}
	return false
}

// bindKeys is the keyboard's share of what the toolbar's buttons do, for an
// operator with a hand on the keys: plus and minus make the screen larger
// or smaller, nought brings the whole of it back, and control-Z steps one
// state back with control-shift-Z, or control-Y, putting it again. Tab and
// Enter are bound by no one: the nodes take the focus one after another and
// answer Enter as they answer a press, and the arrows go to the scroll
// container the screen sits in, which pans it as it does for a wheel.
//
// They are bound under the screen's own handle rather than the window's, so
// a key typed into a field elsewhere stays in that field and the screen is
// only moved while the focus sits inside it.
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

// roll steps the screen one state back or forward and tells the app it did.
// A screen with nothing to roll says so by not moving: the key is taken
// either way, which is what a person pressing it came to check.
func (s *screen) roll(back bool) {
	moved := s.doc.Undo()
	if !back {
		moved = s.doc.Redo()
	}
	if moved && s.props.Change != nil {
		s.props.Change()
	}
}

// buildToolbar floats the ways to make the screen larger or smaller, and the
// two that step through what was changed on it, over the canvas for an
// operator with no keyboard to hand. It draws its own squares rather than
// borrow a button: the screen sits below the widget layer.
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
