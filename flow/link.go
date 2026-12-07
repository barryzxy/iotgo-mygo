package flow

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The flow's dash and how fast it runs, in the screen's units: a segment as
// long as ten units with eight between them,
// at two and a half of them a
// second, which is what a pipe looks like while it carries.
const (
	flowOn    = 10
	flowOff   = 8
	flowSpeed = 24
	// pulseTime is how long a check takes out to the far port and back.
	pulseTime = 2
)

// The comet that runs along a glowing pipe: a tail of this many of the
// screen's units, cut into this many strokes that fade and thin toward its
// back, at its own pace rather than the
// dash's, and a bead of a head in
// front of them.
const (
	glowTail  = 90
	glowSegs  = 6
	glowSpeed = 120
)

// portMarks is the ask to square a pipe's ends: off for a screen read off
// a wall, on for one being laid out, where a port is what the pointer
// aims at. bg is the canvas behind the pipe, which edges a socket off
// the face it sits on.
type portMarks struct {
	on bool
	bg style.Color
}

// drawnLink is a pipe as the painter needs it: its route in the screen's
// units, its look, and whether it carries. The route and the liveness come
// out as the screen builds, because a paint runs more than once a frame and
// must call no one.
type drawnLink struct {
	link  Link
	pts   []Point
	paint linkPaint
	state State
	live  bool
	flow  FlowKind
	len   float32
}

// planLinks routes every link with both ends on the screen. One whose ports
// land on the same place routes to nothing and is left out.
func planLinks(d *Doc, pal Palette, v *values) []drawnLink {
	links := d.VisibleLinks()
	out := make([]drawnLink, 0, len(links))
	for _, l := range links {
		pts := route(d, l, pal.Stub)
		if len(pts) < 2 {
			continue
		}
		out = append(out, drawnLink{
			link:  l,
			pts:   pts,
			paint: pal.Link(l.Style),
			state: v.linkState(l),
			live:  v.live(l),
			flow:  l.Flow,
			len:   pathLen(pts),
		})
	}
	return out
}

// paintLinks strokes every pipe in one pass, then what runs along the live
// ones, the heads saying which way they go, and the sockets at their ends
// when the screen shows them. It says whether any of it moves, which is how
// a still screen comes to ask for no frames.
func paintLinks(p *ui.Painter, r ui.Rect, zoom float32, pal Palette, links []drawnLink, marks portMarks) bool {
	moving := false
	now := float64(p.Now().UnixMicro()) / 1e6
	for _, l := range links {
		path := routePath(l.pts, r, zoom, pal.Corner)
		col := l.paint.Dead
		switch {
		case l.state == StateAlarm || l.state == StateFault:
			// A pipe carrying a condition the operator must act on is
			// coloured with the condition, so a line can show trouble it
			// still runs along.
			col = l.paint.Alarm
		case l.live:
			col = l.paint.Live
		}
		width := l.paint.Width * zoom
		if l.flow == FlowNone || !l.live {
			if lens := scaleAll(l.paint.Dash, zoom); len(lens) > 0 {
				path = path.Dash(0, lens...)
			}
		}
		p.StrokePath(path.Cap(ui.RoundCap).Join(ui.RoundJoin), width, col)
		if heads := l.paint.Arrows; heads != ArrowNever {
			s := pal.Arrow * zoom
			if heads == ArrowBoth || heads == ArrowAlways || heads == ArrowAuto && l.flow != FlowNone {
				head(p, endAt(r, l.pts, zoom, true), dir(l.pts, true), s, col)
			}
			if heads == ArrowBoth {
				head(p, endAt(r, l.pts, zoom, false), neg(dir(l.pts, false)), s, col)
			}
		}
		if l.flow != FlowNone && l.live {
			moving = true
			if l.flow == FlowGlow {
				glow(p, r, zoom, pal, l, now)
			} else if on, off, offset := flowDash(l, now, zoom); on > 0 {
				p.StrokePath(path.Dash(offset, on, off), width, pal.Flow)
			}
		}
		// Drawn after the dash that runs over the whole route, so a socket
		// keeps its square instead of showing whatever dash landed on it.
		ports(p, r, zoom, pal, l, col, marks)
	}
	return moving
}

// ports squares both ends of one pipe. Half of each lies under the node's
// own face, which is what makes it read as a socket rather than as the
// last pixel of a line.
func ports(p *ui.Painter, r ui.Rect, zoom float32, pal Palette, l drawnLink, col style.Color, marks portMarks) {
	size := pal.PortSize * zoom
	if !marks.on || size < 2 {
		// A socket under two DIPs is a smudge: the same cut paintGrid makes of
		// its lines closer than two of them.
		return
	}
	for atEnd := range 2 {
		at := endAt(r, l.pts, zoom, atEnd == 1)
		box := ui.Rect{X: at.X - size/2, Y: at.Y - size/2, W: size, H: size}
		p.Fill(box, col, 1.5)
		p.Border(box, marks.bg, max(1, zoom), 1.5)
	}
}

// glow runs the comet along a pipe: how
// far the clock says its head has got
// to, and the tail behind it in strokes that fade toward the back. Those
// places are lengths measured along the route rather than across the window,
// so the tail bends where the pipe bends and keeps its pace at any zoom.
func glow(p *ui.Painter, r ui.Rect, zoom float32, pal Palette, l drawnLink, now float64) {
	if l.len <= glowTail/glowSegs {
		// A pipe no longer than one stroke of the tail has nowhere for a
		// comet to run, and would show nothing but a dot at either end.
		return
	}
	// The head runs the pipe and then a stretch of nothing, so a comet is
	// not seen coming out of the far port whole.
	head := float32(math.Mod(now*glowSpeed, float64(l.len+glowTail)))
	step := glowTail / float32(glowSegs)
	width := max(1, l.paint.Width*zoom)
	for i := range glowSegs {
		a := head - glowTail + step*float32(i)
		pts := between(l.pts, max(a, 0), min(a+step, l.len))
		if len(pts) < 2 {
			continue
		}
		fade := float32(i+1) / glowSegs
		p.StrokePath(routePath(pts, r, zoom, 0).Cap(ui.RoundCap), width*fade, pal.Flow.Alpha(fade*fade))
	}
	if head > l.len {
		return
	}
	// The head is the brightest thing on the pipe, and sits on the pipe.
	at := along(l.pts, head)
	s := max(1.5, width*0.9)
	path := &ui.Path{}
	ellipse(path, r.X+at.X*zoom, r.Y+at.Y*zoom, s, s)
	p.FillPath(path, pal.Flow)
}

// flowDash is the dash of a running pipe: its length and gap in the window's
// DIPs, and how far along it the pattern is now, which is where the time
// says it should be. A pulse is the one
// dash that runs out and back, so its
// gap is all the rest of the pipe
// and its offset goes as a triangle does.
func flowDash(l drawnLink, now float64, zoom float32) (on, off, offset float32) {
	on, off = flowOn*zoom, flowOff*zoom
	if l.flow != FlowPulse {
		per := float64(on + off)
		phase := math.Mod(now*float64(flowSpeed)*float64(zoom), per)
		if l.flow == FlowBackward {
			phase = per - phase
		}
		return on, off, -float32(phase)
	}
	total := float64(l.len * zoom)
	if total <= float64(on) {
		// A pipe shorter than the dash is all dash: nothing to run.
		return 0, 0, 0
	}
	travel := total - float64(on)
	period := pulseTime * total / float64(flowSpeed)
	frac := math.Mod(now/period, 1)
	tri := 1 - math.Abs(2*frac-1)
	return on, float32(total - float64(on)), -float32(tri * travel)
}

// head paints an arrowhead s long at a port: its point on the port, its
// base back along the pipe. A direction of nothing gets no head, so a link
// whose last leg has no length does not show a dot at its end.
func head(p *ui.Painter, at, d Point, s float32, c style.Color) {
	if s <= 0 || (d.X == 0 && d.Y == 0) {
		return
	}
	base := Point{at.X - d.X*s, at.Y - d.Y*s}
	perp := Point{-d.Y * s * 0.4, d.X * s * 0.4}
	path := &ui.Path{}
	path.MoveTo(at.X, at.Y).
		LineTo(base.X+perp.X, base.Y+perp.Y).
		LineTo(base.X-perp.X, base.Y-perp.Y).Close()
	p.FillPath(path, c)
}

// endAt is one end of a route, in the window's DIPs.
func endAt(r ui.Rect, route []Point, zoom float32, atEnd bool) Point {
	p := route[0]
	if atEnd {
		p = route[len(route)-1]
	}
	return Point{r.X + p.X*zoom, r.Y + p.Y*zoom}
}

// scaleAll puts a dash pattern into the window's DIPs.
func scaleAll(lens []float32, zoom float32) []float32 {
	if len(lens) == 0 {
		return nil
	}
	out := make([]float32, len(lens))
	for i, v := range lens {
		out[i] = v * zoom
	}
	return out
}

func neg(p Point) Point { return Point{-p.X, -p.Y} }
