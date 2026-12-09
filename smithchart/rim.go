package smithchart

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// 图表边缘刻度由同一位置的两类读数组成三列数字。印刷图由外向内叠放：
// 最靠边的波长列到外层的反射系数角；vue-smith-chart 在半径外 48、72、32 处绘相同三列。
// 数字随轮圈旋转，故沿半径占用的是字高而非字宽：直立刻度只需站立数字约三分之一径向空间。
// 旋转使外侧可读，圆心下方半圈再转半周，避免底缘诱使歪页。最外列外再画圆，
// 与印刷图及仪器表圈一样把刻度收成一圈带。

// rimColumn 是边缘一列数字：刻度位置及该列数字写出盘边的距离（DIP）。
type rimColumn struct {
	marks []RimMark
	at    float32
}

// rimColumns 按调用方请求顺序（靠盘最近者优先）排列，每列外移以避开前一列。
// 两列波长刻度位置相同、仅数字不同，故可共用一套 RimMark。
func rimColumns(l Labels, pal Palette) []rimColumn {
	var out []rimColumn
	if l.Rings {
		out = append(out, rimColumn{marks: RimTicks(rimStep, rimLabel)})
	}
	if l.RimLoad {
		out = append(out, rimColumn{marks: RimTicksLoad(rimStep, rimLabel)})
	}
	if l.RimDegrees {
		out = append(out, rimColumn{marks: RimDegrees(rimDegreesStep, rimDegreesLabel)})
	}
	// 首列距盘边为 SmallSize 的 RimReach 倍；外列避开前一列数字，且不小于 Palette 的 RimGap。
	at, prevH := pal.RimReach*pal.SmallSize, float32(0)
	for i := range out {
		_, high := rimFigureSize(out[i].marks, pal)
		if i > 0 {
			// 数字随轮圈转，沿半径占字高。两列间距至少为两半字高之和则可错开；
			// 站立数字的字宽只需沿弧向保证，弧上刻度比任何数字都宽。
			at += max(pal.RimGap*pal.SmallSize, (high+prevH)/2+1)
		}
		out[i].at, prevH = at, high
	}
	return out
}

// rimBezel 是包住刻度的外圆相对盘边的半径：在最外列数字外再留半个 RimGap，
// 使刻度读成独立表圈而非散落数字。仅在有列时调用。
func rimBezel(columns []rimColumn, pal Palette) float32 {
	last := columns[len(columns)-1]
	_, high := rimFigureSize(last.marks, pal)
	return last.at + high/2 + pal.RimGap*pal.SmallSize/2
}

// rimFigureSize 返回一列数字的最大字宽与字高，供外列径向避让。
func rimFigureSize(marks []RimMark, pal Palette) (wide, high float32) {
	for _, m := range marks {
		if m.Label == "" {
			continue
		}
		t := shapeText(m.Label, pal.SmallSize)
		if t.width > wide {
			wide = t.width
		}
		// 整列同一字号，字高任取一个标记即可。
		high = t.ascent
	}
	return wide, high
}

// rimFigure 描述轮圈上一数字的布局：盘上周向角、径向半径、弧向与径向占位、
// 标签与 shaping 结果、所属列索引。
type rimFigure struct {
	angle  float64
	radius float32
	x, y   float32
	w, h   float32
	label  string
	fig    text
	column int
}

// rimFigures 将各列数字摆到盘上。与绘制分离以便测试可断言列间不叠字、
// 不超出图表请求的布局，而不依赖像素与字形混合。(w) 为旋转后沿弧占位，(h) 为沿半径占位。
func rimFigures(columns []rimColumn, pal Palette, d disk) []rimFigure {
	var out []rimFigure
	for i, col := range columns {
		for _, m := range col.marks {
			if m.Label == "" {
				continue
			}
			t := shapeText(m.Label, pal.SmallSize)
			radius := d.R + col.at
			x, y := d.out(m.Angle, radius)
			out = append(out, rimFigure{
				angle:  m.Angle,
				radius: radius,
				x:      x, y: y,
				w: t.width, h: t.ascent,
				label: m.Label, fig: t, column: i,
			})
		}
	}
	return out
}

// paintRim 绘制边缘刻度与数字：朝向发生器的波长、朝向负载的波长、反射系数角，
// 外列比内列更靠外以便同时阅读。列刻度间隔 1.44° 与 2° 会重叠，故合并为一条 path，
// 带子是轮圈整体而非某一尺度独有。
func (ch *chart) paintRim(p *ui.Painter, pal Palette, d disk) {
	columns := rimColumns(ch.props.Labels, pal)
	marks := &ui.Path{}
	for _, col := range columns {
		for _, m := range col.marks {
			reach := pal.RimTick
			if m.Label != "" {
				reach = pal.RimTickMajor
			}
			x0, y0 := d.out(m.Angle, d.R)
			x1, y1 := d.out(m.Angle, d.R+reach)
			marks.MoveTo(x0, y0).LineTo(x1, y1)
		}
	}
	p.StrokePath(marks.Cap(ui.ButtCap), max(pal.TickWidth, 0.5), pal.Tick)

	// 封口圆先于数字绘制，数字弧触及处盖在线上而非切断线。
	if len(columns) > 0 {
		bezel := &ui.Path{}
		bezel.Circle(d.CX, d.CY, d.R+rimBezel(columns, pal))
		p.StrokePath(bezel, max(pal.TickWidth, 0.5), pal.Tick)
	}

	for _, f := range rimFigures(columns, pal, d) {
		// 随轮圈旋转，同印刷刻度：沿切线读、顶朝盘外，圆心下再半周转回正向。
		p.Transform(ui.Rotation(rimTurn(f.angle, d.rot)).Around(f.x, f.y), func() {
			f.fig.put(p, f.x, f.y-f.h/2, alignCentre, pal.Small)
		})
	}
}

// rimTurn 返回该盘周角处数字应旋转的度数。角为图表坐标，整盘旋转时刻度一并旋转。
func rimTurn(angle, rot float64) float32 {
	phi := angle - rot
	// 使字顶沿半径向外，与盘外观读刻度方式一致。
	deg := float32(90 - phi*180/math.Pi)
	if math.Sin(phi) < 0 {
		// 圆心下同样旋转会倒立；加半周改从内侧读，读者成本相同。
		deg += 180
	}
	return deg
}
