package flow

import (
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
}

func newScreen(props DiagramProps) *screen {
	s := &screen{props: props, doc: props.Doc, view: props.View, kept: props.View != nil}
	s.labels = withDefaults(props.Labels)
	if s.doc == nil {
		s.doc = &Doc{}
	}
	if s.view == nil {
		s.view = &View{}
	}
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
	c := ui.Current()
	pal := s.palette()
	o := s.props.Options
	data := newData(s.props.Resolver, s.props.Values, o.StaleAfter, c.Now())
	s.bg = pal.Background(s.doc)

	root := ui.Box().Key("diagram").Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip))
	// TODO(mygo 1.0): Bind is gone: keep the element with .Ref(&el)
	root.Bind(&s.view.keys)
	s.bindKeys(o)
	root.Children(func() {
		// TODO(mygo 1.0): .Background(s.bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		canvas := ui.ScrollView().Style(style.Overflow(style.Clip), style.Width(style.Fill), style.Height(style.Fill), style.Background(s.bg)).Key("diagram-canvas").
			TrackScroll(&s.view.Scroll).
			Draw(func(p *ui.Painter, r ui.Rect) {
				if !s.kept {
					return
				}
				// A build knows the canvas's size from the frame before:
				// the first one of a screen, and the first after a window
				// is resized, settle the fit with one more frame.
				if got := s.view.settling(s.doc, r); got > 0 {
					s.view.fit = got
					p.AnimationFrame()
				}
			})
		if o.EnableZoom || o.EnablePan || s.props.OnLinkClick != nil {
			// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
			canvas = canvas.HandleInput(s.pointer(o))
		}
		avail := canvas.Bounds()
		s.zoom = s.view.setZoom(s.doc, avail, o, c.Now())
		if s.view.easing() {
			// The size is drawn from the clock, so the frames that show it
			// moving are asked for here rather than by writing the next one
			// in the view.
			// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
			c.AnimationFrame()
		}
		s.links = planLinks(s.doc, pal, data)
		canvas.Children(func() { s.buildCanvas(pal, data, o.ShowPorts) })
		if o.EnableZoom || o.ShowFitButton || o.EnableHistory {
			s.buildToolbar(pal, o)
		}
		if o.EnableMinimap {
			s.buildMinimap(pal, avail)
		}
	})
	return root
}

// buildCanvas is what the canvas scrolls: a surface the size of the screen
// drawn at this zoom, the pipes under everything on it, and the nodes over
// them, in the order the screen wrote them. showPorts is the ask to square
// where each pipe ends.
func (s *screen) buildCanvas(pal Palette, data *values, showPorts bool) {
	reveal := s.view.takeReveal()
	before := s.view.Hovered
	hovered := ""

	surface := ui.Box().Key("diagram-surface").Style(style.Width(s.doc.Width*s.zoom), style.Height(s.doc.Height*s.zoom)).Style(style.Overflow(style.Clip)).
		Draw(func(p *ui.Painter, r ui.Rect) { paintGrid(p, r, pal, s.zoom) })
	surface.Children(func() {
		pipes := ui.Box().Key("diagram-pipes").Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			if paintLinks(p, r, s.zoom, pal, s.links, portMarks{on: showPorts, bg: s.bg}) {
				p.AnimationFrameRate(30)
			}
		})
		if s.props.OnLinkClick != nil {
			// The pointer says what it is over by turning into a hand only
			// where a pipe is stroked and no part of the plant covers it.
			// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
			pipes = pipes.Style(style.Cursor(style.CursorPointer)).HitTest(func(x, y float32, r ui.Rect) bool {
				return s.pipeAt(Point{(x - r.X) / s.zoom, (y - r.Y) / s.zoom}) != nil
			})
		}
		nodes := s.doc.VisibleNodes()
		for _, n := range nodes {
			el := s.buildNode(n, contentOf(&n, pal, data, s.bg), pal)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if el.Hovered() {
				hovered = n.ID
			}
			if reveal != "" && reveal == n.ID {
				// TODO(mygo 1.0): ScrollIntoViewOptions has one Align for both axes in 1.0 (zero: as little as shows it): Inline was left out
				el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Center})
			}
		}
	})
	// The pointer came onto a node or left
	// one: the app hears of it once, as
	// it changes, rather than every frame the pointer rests there.
	if hovered != before {
		s.view.Hovered = hovered
		if fn := s.props.OnNodeHover; fn != nil {
			if prev := s.doc.NodeByID(before); prev != nil {
				fn(nodeRefOf(*prev), false)
			}
			if next := s.doc.NodeByID(hovered); next != nil {
				fn(nodeRefOf(*next), true)
			}
		}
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

// pointer is the canvas's own take on the wheel, the pinch and the drag:
// what it zooms or pans is its business, and everything else is left to the
// scroll container, which knows how to scroll itself.
//
// A press that holds the canvas rather than a part of the plant is taken,
// which is what brings the moves and the
// release back to it: that is how a
// pipe is known to have been let go
// of rather than dragged past, and how a
// pan knows it is over.
func (s *screen) pointer(o ViewOptions) func(ui.InputEvent) bool {
	fn := s.props.OnLinkClick
	return func(ev ui.InputEvent) bool {
		// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
		switch {
		case o.EnableZoom && ev.Kind == ui.InputZoom:
			s.view.scaleBy(ev.Scale, o)
			return true
		case o.EnableZoom && ev.Kind == ui.InputScroll && ev.Mods&ui.Ctrl != 0:
			switch {
			case ev.DY < 0:
				s.view.ZoomBy(1, o)
			case ev.DY > 0:
				s.view.ZoomBy(-1, o)
			}
			return true
		case ev.Kind == ui.InputPointerDown && ev.Button == 0:
			if (!o.EnablePan && fn == nil) || s.nodeAt(s.docAt(ev.X, ev.Y)) {
				// There is nothing for the canvas to hold here, or the part
				// under the pointer is what the operator aimed at and answers
				// for its own click.
				return false
			}
			here := Point{ev.X, ev.Y}
			s.view.press = &here
			if o.EnablePan {
				s.view.pan = &here
				s.view.panStart = Point{s.view.Scroll.X, s.view.Scroll.Y}
			}
			return true
		case ev.Kind == ui.InputPointerUp:
			press := s.view.press
			s.view.press, s.view.pan = nil, nil
			// A release that strayed, or one the system took, is the end of a
			// drag rather than an operator saying which line they meant.
			if fn == nil || press == nil || ev.Canceled ||
				pointDist(*press, Point{ev.X, ev.Y}) > clickSlop {
				return false
			}
			at := s.docAt(ev.X, ev.Y)
			if l := s.pipeAt(at); l != nil {
				fn(LinkRef{Link: l.link, At: at})
			}
		case o.EnablePan && s.view.pan != nil && ev.Kind == ui.InputPointerMove:
			s.view.Scroll.X = s.view.panStart.X - (ev.X - s.view.pan.X)
			s.view.Scroll.Y = s.view.panStart.Y - (ev.Y - s.view.pan.Y)
			return true
		}
		return false
	}
}

// clickSlop is how far the pointer may stray while it holds a pipe and still
// be said to have let go of that pipe
// rather than of the screen as a whole.
const clickSlop = 4

// docAt is the place in the screen's own units where the canvas's pointer
// is: its content is drawn shifted by however far the canvas was scrolled
// and sized by however far it was zoomed.
func (s *screen) docAt(x, y float32) Point {
	return Point{(x + s.view.Scroll.X) / s.zoom, (y + s.view.Scroll.Y) / s.zoom}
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
