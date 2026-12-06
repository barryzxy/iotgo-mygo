package flow

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// symbol is a screen's symbol read from its path data: the commands it is
// written with, in the data's own units.
type symbol struct {
	cmds []symCmd
	box  Box
}

type symOp uint8

const (
	symMove symOp = iota
	symLine
	symQuad
	symCube
	symClose
)

// symCmd is one command and the one to three points it names.
type symCmd struct {
	op  symOp
	pts [3]Point
}

// Box is the range the data covers, which a screen that names no SVGBox for
// its symbol is drawn in.
func (s *symbol) Box() Box { return s.box }

// into writes the symbol into dst, mapped into the rect it is drawn in. A
// Draw runs again for every frame, and this is a handful of calls; the data
// itself is read once, in symbolPath.
func (s *symbol) into(dst *ui.Path, f fit) *ui.Path {
	for _, c := range s.cmds {
		switch c.op {
		case symMove:
			x, y := f.at(c.pts[0])
			dst.MoveTo(x, y)
		case symLine:
			x, y := f.at(c.pts[0])
			dst.LineTo(x, y)
		case symQuad:
			cx, cy := f.at(c.pts[0])
			x, y := f.at(c.pts[1])
			dst.QuadTo(cx, cy, x, y)
		case symCube:
			c1x, c1y := f.at(c.pts[0])
			c2x, c2y := f.at(c.pts[1])
			x, y := f.at(c.pts[2])
			dst.CubeTo(c1x, c1y, c2x, c2y, x, y)
		case symClose:
			dst.Close()
		}
	}
	return dst
}

// near is where the drawn art comes closest to x,y once the symbol is mapped
// into the rect it is drawn in, so a
// lamp can be set on the line art rather
// than in the empty corner its bounding box leaves. A straight run answers
// by projection; a bend is walked over a dozen short runs, which is near
// enough to say where its ink is.
func (s *symbol) near(f fit, x, y float32) (float32, float32) {
	const steps = 12
	outX, outY, best := x, y, float32(math.MaxFloat32)
	track := func(px, py float32) {
		if d := (px-x)*(px-x) + (py-y)*(py-y); d < best {
			best, outX, outY = d, px, py
		}
	}
	run := func(ax, ay, cx, cy float32) {
		dx, dy := cx-ax, cy-ay
		if l2 := dx*dx + dy*dy; l2 > 0 {
			t := min(max(((x-ax)*dx+(y-ay)*dy)/l2, 0), 1)
			track(ax+t*dx, ay+t*dy)
			return
		}
		track(ax, ay)
	}
	bend := func(at func(t float32) Point) {
		var prev Point
		for i := range steps + 1 {
			p := at(float32(i) / steps)
			if i > 0 {
				ax, ay := f.at(prev)
				cx, cy := f.at(p)
				run(ax, ay, cx, cy)
			}
			prev = p
		}
	}
	var pen, start Point
	for _, c := range s.cmds {
		switch c.op {
		case symMove:
			pen, start = c.pts[0], c.pts[0]
			track(f.at(pen))
		case symLine:
			ax, ay := f.at(pen)
			pen = c.pts[0]
			cx, cy := f.at(pen)
			run(ax, ay, cx, cy)
		case symQuad:
			p0, p1, p2 := pen, c.pts[0], c.pts[1]
			bend(func(t float32) Point {
				u := 1 - t
				return Point{
					X: u*u*p0.X + 2*u*t*p1.X + t*t*p2.X,
					Y: u*u*p0.Y + 2*u*t*p1.Y + t*t*p2.Y,
				}
			})
			pen = p2
		case symCube:
			p0, p1, p2, p3 := pen, c.pts[0], c.pts[1], c.pts[2]
			bend(func(t float32) Point {
				u := 1 - t
				return Point{
					X: u*u*u*p0.X + 3*u*u*t*p1.X + 3*u*t*t*p2.X + t*t*t*p3.X,
					Y: u*u*u*p0.Y + 3*u*u*t*p1.Y + 3*u*t*t*p2.Y + t*t*t*p3.Y,
				}
			})
			pen = p3
		case symClose:
			ax, ay := f.at(pen)
			cx, cy := f.at(start)
			run(ax, ay, cx, cy)
			pen = start
		}
	}
	return outX, outY
}

// symbols caches the path data a screen's symbols are written in, read
// once: a Draw runs again for every frame, and a screen may show dozens of
// the same antenna.
var symbols sync.Map // string -> *symbol

// symbolPath reads path data the first time a screen asks for it and
// returns nil for data that will not parse.
func symbolPath(d string) *symbol {
	if d == "" {
		return nil
	}
	if got, ok := symbols.Load(d); ok {
		sym, _ := got.(*symbol)
		return sym
	}
	sym, err := parseSymbol(d)
	if err != nil {
		sym = nil
	}
	symbols.Store(d, sym)
	return sym
}

// symbolOK reports whether path data can be drawn, for a screen's
// validation.
func symbolOK(d string) bool { return d != "" && symbolPath(d) != nil }

// symCommands are the letters path data is made of. Arcs are among them only
// so they can be turned down: a ui.Path
// has no arc, and half an antenna is
// worse than none.
const symCommands = "MmLlHhVvCcSsQqTtZzAa"

// parseSymbol reads path data as an SVG's d attribute writes it, absolute
// or relative, with the letters a repeated set of parameters leaves out.
func parseSymbol(d string) (*symbol, error) {
	r := &symReader{s: d}
	out := &symbol{}
	var pen, start, ctrl Point
	var last byte
	for {
		c, ok := r.command(last)
		if !ok {
			break
		}
		if c == 'A' || c == 'a' {
			return nil, fmt.Errorf("flow: symbol path data holds an arc, which a path cannot draw")
		}
		rel := c >= 'a'
		up := c &^ 0x20 // the letter's case is all that says relative
		last = c
		if up == 'Z' {
			out.cmds = append(out.cmds, symCmd{op: symClose})
			pen, ctrl, last = start, start, 0
			continue
		}
		for sets, sub := 0, up; ; {
			cmd, next, bend, done, err := r.set(sub, pen, ctrl, rel)
			if err != nil {
				return nil, err
			}
			if done {
				// A command with nothing after it is a screen that was
				// cut off, not a symbol: say so rather than draw half.
				if sets == 0 {
					return nil, fmt.Errorf("flow: symbol path data has a %c with no numbers after it", c)
				}
				break
			}
			sets++
			out.cmds = append(out.cmds, cmd)
			pen, ctrl = next, bend
			if sub == 'M' {
				start = pen
				sub = 'L' // the sets an M needs no letter for are lines
			}
		}
	}
	if r.i < len(r.s) {
		return nil, fmt.Errorf("flow: symbol path data has %q where a command should be", r.s[r.i:])
	}
	if len(out.cmds) == 0 {
		return nil, fmt.Errorf("flow: symbol path data holds nothing to draw")
	}
	out.box = symbolBox(out.cmds)
	return out, nil
}

// symbolBox is the range a symbol's points cover.
func symbolBox(cmds []symCmd) Box {
	var x0, y0, x1, y1 float32 = math.MaxFloat32, math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32
	for _, c := range cmds {
		for _, p := range c.pts[:symPoints(c.op)] {
			x0, y0 = min(x0, p.X), min(y0, p.Y)
			x1, y1 = max(x1, p.X), max(y1, p.Y)
		}
	}
	return Box{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// symPoints is how many of a command's points mean something: the rest of
// its array is left over from the command before.
func symPoints(op symOp) int {
	switch op {
	case symCube:
		return 3
	case symQuad:
		return 2
	}
	return 1
}

// mirror is the control point a smooth curve (S, T) starts from: the one the
// command before ended with, turned around the pen.
func mirror(ctrl, pen Point) Point { return Point{2*pen.X - ctrl.X, 2*pen.Y - ctrl.Y} }

// symReader walks path data one command and one number at a time.
type symReader struct {
	s string
	i int
}

// space steps over the separators path data allows between its numbers.
func (r *symReader) space() {
	for r.i < len(r.s) {
		switch r.s[r.i] {
		case ' ', '\t', '\n', '\r', ',':
			r.i++
			continue
		}
		return
	}
}

// command returns the letter of the next command. ok says there is one to
// read; a number where a command should be repeats the last letter, which
// the sets after the first leave out.
func (r *symReader) command(last byte) (byte, bool) {
	r.space()
	if r.i >= len(r.s) {
		return 0, false
	}
	if c := r.s[r.i]; strings.IndexByte(symCommands, c) >= 0 {
		r.i++
		return c, true
	}
	return last, last != 0
}

// hasNumber says whether a number starts here, which is how a command knows
// its parameters have run out.
func (r *symReader) hasNumber() bool {
	if r.i >= len(r.s) {
		return false
	}
	c := r.s[r.i]
	return c >= '0' && c <= '9' || c == '.' || c == '+' || c == '-'
}

// number reads one SVG number, which may follow the one before it with no
// more than a sign or a point between them: "1.5-2" is two.
func (r *symReader) number() (float32, bool) {
	r.space()
	start := r.i
	if r.i < len(r.s) && (r.s[r.i] == '+' || r.s[r.i] == '-') {
		r.i++
	}
	digits, dot := 0, false
	for r.i < len(r.s) {
		c := r.s[r.i]
		if c >= '0' && c <= '9' {
			digits++
		} else if c == '.' && !dot {
			dot = true
		} else {
			break
		}
		r.i++
	}
	if digits > 0 && r.i < len(r.s) && (r.s[r.i] == 'e' || r.s[r.i] == 'E') {
		save := r.i
		r.i++
		if r.i < len(r.s) && (r.s[r.i] == '+' || r.s[r.i] == '-') {
			r.i++
		}
		exp := 0
		for r.i < len(r.s) && r.s[r.i] >= '0' && r.s[r.i] <= '9' {
			r.i++
			exp++
		}
		if exp == 0 {
			r.i = save
		}
	}
	v, err := strconv.ParseFloat(r.s[start:r.i], 32)
	if err != nil || (!dot && digits == 0) {
		r.i = start
		return 0, false
	}
	return float32(v), true
}

// need reads a number a command cannot go on without.
func (r *symReader) need(up byte) (float32, error) {
	v, ok := r.number()
	if !ok {
		return 0, fmt.Errorf("flow: symbol path data stops in the middle of a %c", up)
	}
	return v, nil
}

// set reads one set of a command's parameters and returns the command it
// makes, where its pen ends and the control point a smooth curve after it
// mirrors. done says the numbers for the command ran out.
func (r *symReader) set(up byte, pen, ctrl Point, rel bool) (cmd symCmd, next, bend Point, done bool, err error) {
	r.space()
	if !r.hasNumber() {
		return cmd, next, bend, true, nil
	}
	// at puts one number where it belongs: moved by the pen for a relative
	// command, in place otherwise.
	at := func(v, base float32) float32 {
		if rel {
			return base + v
		}
		return v
	}
	pair := func() (Point, error) {
		x, err := r.need(up)
		if err != nil {
			return Point{}, err
		}
		y, err := r.need(up)
		if err != nil {
			return Point{}, err
		}
		return Point{at(x, pen.X), at(y, pen.Y)}, nil
	}
	switch up {
	case 'M', 'L':
		p, err := pair()
		if err != nil {
			return cmd, next, bend, false, err
		}
		cmd, next, bend = symCmd{op: symLine}, p, p
		if up == 'M' {
			cmd.op = symMove
		}
		cmd.pts[0] = p
	case 'H', 'V':
		v, err := r.need(up)
		if err != nil {
			return cmd, next, bend, false, err
		}
		p := Point{pen.X, pen.Y}
		if up == 'H' {
			p.X = at(v, pen.X)
		} else {
			p.Y = at(v, pen.Y)
		}
		cmd = symCmd{op: symLine, pts: [3]Point{p}}
		next, bend = p, p
	case 'C':
		c1, err := pair()
		if err != nil {
			return cmd, next, bend, false, err
		}
		c2, err := pair()
		if err != nil {
			return cmd, next, bend, false, err
		}
		to, err := pair()
		if err != nil {
			return cmd, next, bend, false, err
		}
		cmd = symCmd{op: symCube, pts: [3]Point{c1, c2, to}}
		next, bend = to, c2
	case 'S':
		c2, err := pair()
		if err != nil {
			return cmd, next, bend, false, err
		}
		to, err := pair()
		if err != nil {
			return cmd, next, bend, false, err
		}
		cmd = symCmd{op: symCube, pts: [3]Point{mirror(ctrl, pen), c2, to}}
		next, bend = to, c2
	case 'Q':
		c1, err := pair()
		if err != nil {
			return cmd, next, bend, false, err
		}
		to, err := pair()
		if err != nil {
			return cmd, next, bend, false, err
		}
		cmd = symCmd{op: symQuad, pts: [3]Point{c1, to}}
		next, bend = to, c1
	case 'T':
		to, err := pair()
		if err != nil {
			return cmd, next, bend, false, err
		}
		c1 := mirror(ctrl, pen)
		cmd = symCmd{op: symQuad, pts: [3]Point{c1, to}}
		next, bend = to, c1
	}
	return cmd, next, bend, false, nil
}

// pathLen is the length of a polyline in the screen's units, which says how
// far a flow has to run and how long its dashes are.
func pathLen(pts []Point) float32 {
	var total float32
	for i := 1; i < len(pts); i++ {
		total += float32(math.Hypot(float64(pts[i].X-pts[i-1].X), float64(pts[i].Y-pts[i-1].Y)))
	}
	return total
}
