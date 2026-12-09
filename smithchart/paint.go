package smithchart

import (
	"math"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// arcLabel 为电抗弧标号的径向比例，略在弧端内侧，数字落在所标弧上而非图外。
const arcLabel = 0.94

// disk 记录圆盘几何：单位圆心于 UI 的中心与半径（DIP）。图表 y 向上，
// 窗口 y 向下，仅此映射翻转。
type disk struct {
	CX, CY, R float32
	// rot 绕中心顺时针转角（弧度）。测量不变，等同导纳图旋转持有。
	rot float64
}

// turned 返回按 rot 旋转后的 disk。坐标仍为图表平面，视图记读数与盘是否转无关。
func (d disk) turned(rot float64) disk {
	d.rot = rot
	return d
}

// zoomed 按比例放大半径；中心不动，缩放从盒内中心长出，指针与盘共用同一几何。
func (d disk) zoomed(k float32) disk {
	if k > 0 && k != 1 {
		d.R *= k
	}
	return d
}

// diskFor 在矩形为外边距留空后取最大内接圆盘。无空间则半径为零，不绘不读。
func diskFor(r ui.Rect, margin float32) disk {
	side := min(r.W, r.H) / 2
	if side-margin > 0 {
		side -= margin
	}
	if side <= 0 {
		return disk{}
	}
	return disk{CX: r.X + r.W/2, CY: r.Y + r.H/2, R: side}
}

// offset 将 disk 平移到所在盒子的屏幕位置。
func (d disk) offset(dx, dy float32) disk {
	return disk{CX: d.CX + dx, CY: d.CY + dy, R: d.R, rot: d.rot}
}

// spin 在图表平面上旋转一点。互为逆变换；at 与 gammaAt 须共用 spin，否则指针与图不一致。
func spin(re, im, rot float64) (float64, float64) {
	if rot == 0 {
		return re, im
	}
	c, s := math.Cos(rot), math.Sin(rot)
	return re*c - im*s, re*s + im*c
}

// at 将图表平面上的 Gamma 映到屏幕坐标。
func (d disk) at(g Gamma) (x, y float32) {
	re, im := spin(g.Re, g.Im, -d.rot)
	return d.CX + d.R*float32(re), d.CY - d.R*float32(im)
}

// out 从圆心沿图表角方向、距心 at（DIP）取点，用于盘缘外标注；转角盘周向刻度一并旋转。
func (d disk) out(angle float64, at float32) (x, y float32) {
	angle -= d.rot
	return d.CX + at*float32(math.Cos(angle)), d.CY - at*float32(math.Sin(angle))
}

// gammaAt 由屏幕点反读图表平面 Gamma，供指针测量。
func (d disk) gammaAt(x, y float32) Gamma {
	if d.R <= 0 {
		return Gamma{}
	}
	re, im := spin(float64((x-d.CX)/d.R), float64((d.CY-y)/d.R), d.rot)
	return Gamma{Re: re, Im: im}
}

// circle 向 path 追加完整圆环；半径按 disk 缩放到 DIP，曲线自行闭合。
func circle(path *ui.Path, d disk, c Circle) {
	cx, cy := d.at(Gamma{Re: c.CX, Im: c.CY})
	path.Circle(cx, cy, d.R*float32(c.R))
}

// arc 追加开口圆弧段，两端落在盘缘，接缝由描边处理。
func arc(path *ui.Path, d disk, a Arc) {
	x, y := d.at(a.At(0))
	path.MoveTo(x, y)
	forSeg(a.CX, a.CY, a.R, a.From, a.Sweep(), func(p0, c1, c2, p3 Gamma) {
		c1x, c1y := d.at(c1)
		c2x, c2y := d.at(c2)
		e0x, e0y := d.at(p3)
		path.CubeTo(c1x, c1y, c2x, c2y, e0x, e0y)
	})
}

// forSeg 将圆弧切成至多四段三次贝塞尔，在图表平面回调端点与控制点。
// ui.Path 无弧命令；四分之一圆已是三次曲线在半径千分之一内的上限。
//
// 控制点沿圆切线外推；反向扫掠时推距取反，故因子带 sweep 符号而非绝对值。
func forSeg(cx, cy, r, from, sweep float64, fn func(p0, c1, c2, p3 Gamma)) {
	const quarter = math.Pi / 2
	n := int(math.Ceil(math.Abs(sweep) / quarter))
	if n < 1 {
		n = 1
	}
	step := sweep / float64(n)
	k := 4 * math.Tan(step/4) / 3 * r
	for i := 0; i < n; i++ {
		a0 := from + float64(i)*step
		a1 := a0 + step
		p0 := point(cx, cy, r, a0)
		p3 := point(cx, cy, r, a1)
		fn(
			p0,
			Gamma{Re: p0.Re - k*math.Sin(a0), Im: p0.Im + k*math.Cos(a0)},
			Gamma{Re: p3.Re + k*math.Sin(a1), Im: p3.Im - k*math.Cos(a1)},
			p3,
		)
	}
}

// point 为圆上给定角度的图表坐标。
func point(cx, cy, r, angle float64) Gamma {
	return Gamma{Re: cx + r*math.Cos(angle), Im: cy + r*math.Sin(angle)}
}

// shaped 缓存已整形字形；每帧 Draw 重复，尺寸不变则环标数字可复用。
var shaped sync.Map // 键为文案与整形字号

// align 标号相对锚点的水平对齐方式。
const (
	alignLeft = iota
	alignCentre
	alignRight
)

// text 为已整形字形及占位宽、基线上 ascent。
type text struct {
	glyphs []ui.Glyph
	width  float32
	ascent float32
}

// shapeText 整形字符串，命中缓存则直接返回。
func shapeText(s string, size float32) text {
	key := struct {
		s    string
		size float32
	}{s, size}
	if got, ok := shaped.Load(key); ok {
		return got.(text)
	}
	f := ui.Font{Size: size}
	g := ui.Shape(s, f)
	t := text{ascent: f.Metrics().Ascent}
	if len(g) > 0 {
		off := g[0].X
		for i := range g {
			g[i].X -= off
		}
		last := g[len(g)-1]
		t.glyphs, t.width = g, last.X+last.Advance
	}
	shaped.Store(key, t)
	return t
}

// put 在 (x,y) 按左、中、右对齐绘制字形，顶边对齐 y。
func (t text) put(p *ui.Painter, x, y float32, align int, c s.Color) {
	if len(t.glyphs) == 0 {
		return
	}
	switch align {
	case alignCentre:
		x -= t.width / 2
	case alignRight:
		x -= t.width
	}
	p.Glyphs(t.glyphs, x, y+t.ascent, c)
}
