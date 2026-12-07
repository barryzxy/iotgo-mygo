package flow

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The overview floated beside a screen: how wide and how tall it may grow,
// how far it stands from the canvas's edge, and how thick the box of what
// it is holding is. The edge is the toolbar's own distance, so the two sit
// the same way in the two far corners of the board.
const (
	minimapWide = 180
	minimapTall = 110
	minimapEdge = 10
	minimapLine = 1
)

// minimapScale is how much of a screen fits the box it is drawn in, or
// zero for a screen with nothing to draw.
func minimapScale(d *Doc, wide, tall float32) float32 {
	if d.Width <= 0 || d.Height <= 0 || wide <= 0 || tall <= 0 {
		return 0
	}
	return min(wide/d.Width, tall/d.Height)
}

// windowBox is the part of the screen the canvas is holding: how far it was
// scrolled, and how much a frame of that size takes at this zoom. It is
// kept within the screen, since a canvas wider than the board shows the
// whole of it and no more.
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

// scrollFor is how far the canvas has to be scrolled for a place on the
// screen to sit in its middle. Negative asks are answerless: the container
// would refuse them, and a press near the start should land there.
func scrollFor(at Point, avail ui.Rect, zoom float32) (x, y float32) {
	if zoom <= 0 {
		return 0, 0
	}
	return max(0, at.X*zoom-avail.W/2), max(0, at.Y*zoom-avail.H/2)
}

// paintMinimap draws the screen small: a block for every part that shows,
// the chosen one with the accent so an operator sees what they picked, and
// the box of what the canvas is holding over both.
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
	// The box takes the accent, the one color the map has left: the blocks
	// are muted and the card is the face of a node, so anything darker would
	// read as the card's own frame.
	p.Border(ui.Rect{
		X: r.X + win.X*scale, Y: r.Y + win.Y*scale,
		W: win.W * scale, H: win.H * scale,
	}, pal.Accent, minimapLine, 1)
}

// buildMinimap floats the whole screen at the canvas's other corner from its
// toolbar: someone zoomed into one part of a board needs to know which part,
// and to reach another without hunting for the wheel.
func (s *screen) buildMinimap(pal Palette, avail ui.Rect) {
	scale := minimapScale(s.doc, minimapWide, minimapTall)
	if scale <= 0 {
		return
	}
	sc := s.view.scroll()
	// The map is one element that stands for as long as the screen does, and
	// is painted again as the canvas moves: making it again instead would
	// take the pointer's hold away from a drag crossing it.
	var win Box
	el := ui.Box().Key("diagram-minimap").Style(style.Position(style.Absolute), style.Left(minimapEdge), style.Bottom(minimapEdge), style.Radius(4), style.Background(pal.NodeFill), style.BorderWidth(1), style.BorderColor(pal.NodeBorder), style.Cursor(style.CursorPointer)).Style(style.Width(s.doc.Width*scale), style.Height(s.doc.Height*scale)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			paintMinimap(p, r, s.doc, scale, win, pal, s.view.Selected)
		}).
		Role(ui.RoleImage).Label(s.labels.Minimap).
		OnPointer(func(ev ui.PointerEvent) { s.overview(scale, avail, ev) })
	// The scroll is followed here, and the box drawn again, which is what
	// makes the box of it follow the canvas the operator drags about.
	ui.Effect(func() {
		at := windowBox(s.doc, sc.X(), sc.Y(), avail, s.zoomed.Get())
		if at == win {
			return
		}
		win = at
		el.Repaint()
	})
}

// overview is a press on that map: where it lands the canvas jumps, and a
// drag held there takes the box along with the pointer. A move with nothing
// held is the pointer passing over, which scrolls nothing.
func (s *screen) overview(scale float32, avail ui.Rect, ev ui.PointerEvent) {
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			return
		}
		s.view.look = true
		// Grabbing the overview moves the whole canvas, so the grab is heard
		// once, on the press rather than on every step of the drag.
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
