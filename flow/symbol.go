package flow

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// symbol 是从路径数据读出的画面符号：命令序列，单位与数据一致。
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

// symCmd 是一条命令及其一至三个点。
type symCmd struct {
	op  symOp
	pts [3]Point
}

// Box 返回数据覆盖范围；未指定 SVGBox 的符号按此绘制。
func (s *symbol) Box() Box { return s.box }

// into 将符号写入 dst 并映射进绘制矩形。Draw 每帧重跑但仅少量调用；数据在 symbolPath 只读一次。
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

// near 返回符号映射进矩形后墨迹最靠近 (x,y) 的点，使灯落在线稿上而非外框空角。直线用投影，曲线分十二小段逼近。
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

// symbols 缓存符号路径数据，只解析一次：Draw 每帧重跑，同屏可绘大量相同天线。
var symbols sync.Map // string -> *symbol

// symbolPath 首次请求时读路径数据，无法解析则返回 nil。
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

// symbolOK 报告路径数据是否可绘制，供画面 Validate。
func symbolOK(d string) bool { return d != "" && symbolPath(d) != nil }

// symCommands 为路径数据所含字母。含弧只为能拒绝：ui.Path 无弧，半根天线不如没有。
const symCommands = "MmLlHhVvCcSsQqTtZzAa"

// parseSymbol 按 SVG d 属性规则读路径，支持绝对/相对及省略重复命令字母。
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
		up := c &^ 0x20 // 大小写区分相对命令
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
				// 命令后无数表示数据被截断，应报错而非画半幅。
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
				sub = 'L' // M 之后省略的重复命令视为 L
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

// symbolBox 为符号点覆盖的范围。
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

// symPoints 为命令有效点数，数组余量来自上一命令。
func symPoints(op symOp) int {
	switch op {
	case symCube:
		return 3
	case symQuad:
		return 2
	}
	return 1
}

// mirror 为平滑曲线 S/T 的起控点：上一命令末控点关于笔点镜像。
func mirror(ctrl, pen Point) Point { return Point{2*pen.X - ctrl.X, 2*pen.Y - ctrl.Y} }

// symReader 逐命令、逐数字遍历路径数据。
type symReader struct {
	s string
	i int
}

// space 跳过路径数据允许的数字间分隔符。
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

// command 返回下一命令字母。ok 表示可读；该有字母却是数字则重复上一字母（省略写法）。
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

// hasNumber 报告此处是否开始数字，供命令判断参数是否读完。
func (r *symReader) hasNumber() bool {
	if r.i >= len(r.s) {
		return false
	}
	c := r.s[r.i]
	return c >= '0' && c <= '9' || c == '.' || c == '+' || c == '-'
}

// number 读一个 SVG 数字；可与前一数仅隔符号或小数点相连，如 "1.5-2" 为两个数。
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

// need 读取命令不可或缺的数字。
func (r *symReader) need(up byte) (float32, error) {
	v, ok := r.number()
	if !ok {
		return 0, fmt.Errorf("flow: symbol path data stops in the middle of a %c", up)
	}
	return v, nil
}

// set 读命令的一组参数，返回命令、笔终点及后续平滑曲线镜像用控点。done 表示该命令数字已尽。
func (r *symReader) set(up byte, pen, ctrl Point, rel bool) (cmd symCmd, next, bend Point, done bool, err error) {
	r.space()
	if !r.hasNumber() {
		return cmd, next, bend, true, nil
	}
	// at 将数值放到正确坐标：相对命令加笔点，绝对命令直接用。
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

// pathLen 为折线在画面单位中的长度，决定流动距离与虚线尺度。
func pathLen(pts []Point) float32 {
	var total float32
	for i := 1; i < len(pts); i++ {
		total += float32(math.Hypot(float64(pts[i].X-pts[i-1].X), float64(pts[i].Y-pts[i-1].Y)))
	}
	return total
}
