package flow

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 流动的虚线样式与速度（画面单位）：长十单位、间隔八，
// 每秒二又二分之一格，即载流管道的观感。
const (
	flowOn    = 10
	flowOff   = 8
	flowSpeed = 24
	// pulseTime 为一次校验往返远端端口的时间。
	pulseTime = 2
)

// 沿发光管运行的彗星：尾长此 many 画面单位，分成若干渐淡渐细的笔画，自有速度而非跟虚线；
// 前方为头部珠。
const (
	glowTail  = 90
	glowSegs  = 6
	glowSpeed = 120
)

// portMarks 为是否在管端画方口：墙面只读屏关闭，编排屏开启，端口即指针目标。
// bg 为管后画布，用于把 socket 与所在面勾开。
type portMarks struct {
	on bool
	bg style.Color
}

// drawnLink 是绘制所需的管线：画面单位路由、外观、是否载流。路由与活性在构建时算出，
// 因 paint 一帧可多次且不得回调。
type drawnLink struct {
	link  Link
	pts   []Point
	paint linkPaint
	state State
	live  bool
	flow  FlowKind
	len   float32
}

// planLinks 为两端均在屏上的连线路由。端口落同处者路由为空且省略。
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

// paintLinks 一次描边所有管，再画载流上的流动、方向箭头，以及显示端口时的管端方口。
// 返回是否有运动，静止屏据此不需帧。
func paintLinks(p *ui.Painter, r ui.Rect, zoom float32, pal Palette, links []drawnLink, marks portMarks) bool {
	moving := false
	now := float64(p.Now().UnixMicro()) / 1e6
	for _, l := range links {
		path := routePath(l.pts, r, zoom, pal.Corner)
		col := l.paint.Dead
		switch {
		case l.state == StateAlarm || l.state == StateFault:
			// 须操作员处置的状态着色管线，线仍可流动却显故障。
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
		// 在覆盖全路的虚线之后绘制，socket 保持方口而非显示落在上面的虚线段。
		ports(p, r, zoom, pal, l, col, marks)
	}
	return moving
}

// ports 为一条管两端画方口。各有一半在节点面下，读作插口而非线的末像素。
func ports(p *ui.Painter, r ui.Rect, zoom float32, pal Palette, l drawnLink, col style.Color, marks portMarks) {
	size := pal.PortSize * zoom
	if !marks.on || size < 2 {
		// 不足两 DIP 的 socket 是污斑：同 paintGrid 对密线的裁切。
		return
	}
	for atEnd := range 2 {
		at := endAt(r, l.pts, zoom, atEnd == 1)
		box := ui.Rect{X: at.X - size/2, Y: at.Y - size/2, W: size, H: size}
		p.Fill(box, col, 1.5)
		p.Border(box, marks.bg, max(1, zoom), 1.5)
	}
}

// glow 沿管运行彗星：按时钟得头部位置，尾后渐淡笔画。长度为沿路度量而非横穿窗口，
// 故尾随弯管且任意 zoom 速度一致。
func glow(p *ui.Painter, r ui.Rect, zoom float32, pal Palette, l drawnLink, now float64) {
	if l.len <= glowTail/glowSegs {
		// 短于尾一段的管无处跑彗星，两端只会是点。
		return
	}
	// 头跑完管再经一段空白，彗星不会整颗从远端冒出来。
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
	// 头是管上最亮处，且贴在管上。
	at := along(l.pts, head)
	s := max(1.5, width*0.9)
	path := &ui.Path{}
	ellipse(path, r.X+at.X*zoom, r.Y+at.Y*zoom, s, s)
	p.FillPath(path, pal.Flow)
}

// flowDash 为运行管的虚线：窗口 DIP 中的段长与间隔，及当前图案偏移。Pulse 为单程往返的一格，
// 间隙为管余长，偏移按三角波走。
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
		// 短于一段虚线的管全是虚线：无从奔跑。
		return 0, 0, 0
	}
	travel := total - float64(on)
	period := pulseTime * total / float64(flowSpeed)
	frac := math.Mod(now/period, 1)
	tri := 1 - math.Abs(2*frac-1)
	return on, float32(total - float64(on)), -float32(tri * travel)
}

// head 在端口画长 s 的箭头：尖端在端口，底沿管后退。零方向不画头，末段无长度则不画端点。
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

// endAt 为路由一端在窗口 DIP 中的坐标。
func endAt(r ui.Rect, route []Point, zoom float32, atEnd bool) Point {
	p := route[0]
	if atEnd {
		p = route[len(route)-1]
	}
	return Point{r.X + p.X*zoom, r.Y + p.Y*zoom}
}

// scaleAll 将虚线图案缩放到窗口 DIP。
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
