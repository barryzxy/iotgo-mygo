package smithchart

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// slot 是图表上一个数字的布局：中心位置、顶基线与字形。
// 与绘制分离，以便在拥挤阶梯上判断是否会叠字，而无需扫像素。
type slot struct {
	x, y float32
	fig  text
}

// box 返回字形占位框：以位置为中心，自顶向下高为 ascent。
func (s slot) box() (x0, y0, x1, y1 float32) {
	return s.x - s.fig.width/2, s.y, s.x + s.fig.width/2, s.y + s.fig.ascent
}

// covers 判断字形是否与给定矩形相交。
func (s slot) covers(x0, y0, x1, y1 float32) bool {
	a, b, c, d := s.box()
	return a < x1 && x0 < c && b < y1 && y0 < d
}

// hasRoom 判断新字与已排字之间是否留有 gap。叠字会变成错误第三读数，
// 拥挤时让先写的保留，不把带子里涂满墨。
func hasRoom(laid []slot, s slot, gap float32) bool {
	x0, y0, x1, y1 := s.box()
	for _, o := range laid {
		if o.covers(x0-gap, y0-gap, x1+gap, y1+gap) {
			return false
		}
	}
	return true
}

// figureGap 是两数字间最小留白，按较小字号的一半取，以免挤成一字。
func figureGap(pal Palette) float32 { return pal.SmallSize / 2 }

// paint 绘制一帧：圆盘与网格、标号、调用方测量叠加层及指针读数。
func (ch *chart) paint(p *ui.Painter, pal Palette, d disk, r ui.Rect) {
	if d.R <= 0 {
		return
	}
	face := &ui.Path{}
	circle(face, d, Circle{R: 1})
	p.FillPath(face, pal.Disk)

	ch.paintFine(p, pal, d)
	ch.paintGrid(p, pal, d)
	if ch.props.Labels.StandingWave {
		ch.paintWave(p, pal, d)
	}
	// 先预订读数相关数字：测量是看图目的；与读数或名称冲突的环标让路。
	laid := ch.bookReading(pal, d)
	ch.paintLabels(p, pal, d, &laid)

	// 扫掠越盘（如经负电阻）在边缘截断，不压住周围数字。
	// 单点不入 clip：一点一读，圆点要么完整要么不画。
	p.ClipPath(face, func() {
		for i, t := range ch.props.Traces {
			ch.paintTrace(p, d, pal, t, i)
		}
	})
	ch.paintPoints(p, pal, d)
	ch.paintReadout(p, pal, d, r)
}

// strokePath 按角色线宽、颜色与 Style 描边一条 path。
// 可设线型的线均经此绘制；palette 增线型不会漏绘；
// 线宽下限只在此处声明。
func strokePath(p *ui.Painter, path *ui.Path, w float32, c s.Color, s Style) {
	w = max(w, 0.5)
	s.apply(path, w)
	p.StrokePath(path, w, c)
}

// paintGrid 描所请求的网格、参考线及外缘。每网一条 path、一次描边，
// 避免成百曲线各自 Stroke。
func (ch *chart) paintGrid(p *ui.Painter, pal Palette, d disk) {
	ch.paintNet(p, pal, d, ch.resistance(pal, d), ch.reactance(pal, d),
		pal.Ring, pal.RingWidth, StyleSolid)
	if ch.props.Grid.Admittance {
		// 第二网即第一网反向持有，同盘转半圈，而非另算曲线：
		// 电导即自短路端阅读的电阻。
		ch.paintNet(p, pal, ch.admittanceDisk(d), ch.admittanceResistance(pal, d),
			ch.admittanceReactance(pal, d), pal.Admittance, pal.AdmittanceWidth, pal.AdmittanceStyle)
	}
	if ch.props.Labels.Quality {
		ch.paintQuality(p, pal, d)
	}

	// 轴为零电抗线，每条电阻环均与之相交。
	if ch.props.Labels.Axis {
		axis := &ui.Path{}
		x0, y0 := d.at(Gamma{Re: -1})
		x1, y1 := d.at(Gamma{Re: 1})
		axis.MoveTo(x0, y0).LineTo(x1, y1)
		strokePath(p, axis.Cap(ui.ButtCap), pal.RingWidth, pal.Axis, StyleSolid)
	}
	// 另一坐标线与轴正交，对应相位偏离轴九十度的点。
	if ch.props.Labels.Coordinates {
		cross := &ui.Path{}
		x0, y0 := d.at(Gamma{Im: -1})
		x1, y1 := d.at(Gamma{Im: 1})
		cross.MoveTo(x0, y0).LineTo(x1, y1)
		strokePath(p, cross.Cap(ui.ButtCap), pal.RingWidth, pal.Axis, StyleSolid)
	}

	edge := &ui.Path{}
	circle(edge, d, Circle{R: 1})
	p.StrokePath(edge, max(pal.EdgeWidth, 0.5), pal.Edge)
}

// paintNet 在指定 disk 上以给定色、线宽与 Style 绘一族电阻环与一族电抗弧。
// 阻抗网与导纳网为同一两族曲线相差半圈；较细者标示读数取自哪一网。
func (ch *chart) paintNet(p *ui.Painter, pal Palette, d disk, rs, xs []float64, c s.Color, w float32, s Style) {
	path := &ui.Path{}
	for _, v := range rs {
		if ring, ok := ResistanceRing(v); ok {
			circle(path, d, ring)
		}
	}
	for _, v := range xs {
		if a, ok := ReactanceRing(v); ok {
			arc(path, d, a)
		}
	}
	strokePath(p, path, w, c, s)
}

// paintQuality 描等 Q 弧，各含轴下镜像：同一 Q 的感性与容性半弧，同一圆的两段而非两圆。
func (ch *chart) paintQuality(p *ui.Painter, pal Palette, d disk) {
	path := &ui.Path{}
	for _, q := range DefaultQ() {
		a, ok := QCircle(q)
		if !ok {
			continue
		}
		arc(path, d, a)
		arc(path, d, Arc{CX: a.CX, CY: -a.CY, R: a.R, From: -a.To, To: -a.From})
	}
	strokePath(p, path, pal.RingWidth, pal.Quality, pal.QualityStyle)
}

// admittanceDisk 为第二网的绘制 disk：比当前阅读朝向再转半圈，
// 使导纳阅读时两网仍差半圈而非重叠。
func (ch *chart) admittanceDisk(d disk) disk { return d.turned(d.rot + math.Pi) }

// paintLabels 书写命名网格的数字。电阻环标在轴上方过轴点；电抗弧标在远离开路端、
// 弧终止处。周缘标在盘外，由视图边距留出。均避让已订读数与先排字，因密梯环数远超轴旁空间。
func (ch *chart) paintLabels(p *ui.Painter, pal Palette, d disk, laid *[]slot) {
	ch.paintNetLabels(p, pal, d, laid, ch.resistance(pal, d), ch.reactance(pal, d),
		ch.props.Labels.Resistance, ch.props.Labels.Reactance, pal.Text)
	if ch.props.Grid.Admittance && (ch.props.Labels.Conductance || ch.props.Labels.Susceptance) {
		// 第二网标号用其专色：两网相交，错网数字会被当成正确读数。
		ch.paintNetLabels(p, pal, ch.admittanceDisk(d), laid, ch.admittanceResistance(pal, d),
			ch.admittanceReactance(pal, d), ch.props.Labels.Conductance,
			ch.props.Labels.Susceptance, pal.Admittance)
	}
	if ch.props.Labels.Quality {
		ch.paintQualityLabels(p, pal, d, laid)
	}
	if ch.props.Labels.anyRim() {
		ch.paintRim(p, pal, d)
	}
}

// bookReading 沿轴预订读数占用的排版：各点 VSWR 环标、指针请求的 VSWR，以及点名。
func (ch *chart) bookReading(pal Palette, d disk) []slot {
	var laid []slot
	gap := figureGap(pal)
	book := func(s slot) {
		if hasRoom(laid, s, gap) {
			laid = append(laid, s)
		}
	}
	for _, pt := range ch.props.Points {
		g := FromZ(pt.Z)
		if !g.Inside() {
			continue
		}
		if pt.Name != "" {
			book(nameSlot(d, pal, g, pt.Name))
		}
		if pt.VSWR {
			if ring, ok := VSWRCircle(g.VSWR()); ok {
				book(vswrSlot(d, pal, g.VSWR(), ring.R))
			}
		}
	}
	if ch.view.Shown {
		if ring, ok := VSWRCircle(ch.view.gamma.VSWR()); ok {
			book(vswrSlot(d, pal, ch.view.gamma.VSWR(), ring.R))
		}
	}
	return laid
}

// paintNetLabels 按 netSlots 位置写一网标号，让位已订文字；无隙则跳过，曲线仍绘，
// 无名曲线可邻推读，叠字则两处皆不可读。
func (ch *chart) paintNetLabels(p *ui.Painter, pal Palette, d disk, laid *[]slot,
	rs, xs []float64, numberRings, numberArcs bool, c s.Color) {
	gap := figureGap(pal)
	for _, s := range netSlots(d, pal, rs, xs, numberRings, numberArcs) {
		if !hasRoom(*laid, s, gap) {
			continue
		}
		*laid = append(*laid, s)
		s.fig.put(p, s.x, s.y, alignCentre, c)
	}
}

// netSlots 布局一网标号：环在朝短路端过轴处，弧在自身曲线末端。
// 与绘制分离，拥挤时可判哪些数字有隙，无需遍历盒内像素。
func netSlots(d disk, pal Palette, rs, xs []float64, numberRings, numberArcs bool) []slot {
	var out []slot
	if numberRings {
		for _, v := range rs {
			t := shapeText(formatValue(v), pal.TextSize)
			x, y := d.at(ResistanceLabel(v))
			out = append(out, slot{x: x, y: y - pal.TextSize - 3, fig: t})
		}
	}
	if numberArcs {
		for _, v := range xs {
			t := shapeText(formatValue(v), pal.SmallSize)
			x, y := d.at(ReactanceLabel(v))
			out = append(out, slot{x: x, y: y - t.ascent/2, fig: t})
		}
	}
	return out
}

// paintQualityLabels 在各 Q 弧顶端写标号，远离本弧与他标共用的轴。
func (ch *chart) paintQualityLabels(p *ui.Painter, pal Palette, d disk, laid *[]slot) {
	gap := figureGap(pal)
	for _, q := range DefaultQ() {
		t := shapeText(formatValue(q), pal.SmallSize)
		x, y := d.at(QLabel(q))
		// 锚于 x+t.width 右对齐，等同外移半字宽后居中。
		s := slot{x: x + t.width/2, y: y - t.ascent/2, fig: t}
		if !hasRoom(*laid, s, gap) {
			continue
		}
		*laid = append(*laid, s)
		s.fig.put(p, s.x, s.y, alignCentre, pal.Quality)
	}
}

// paintTrace 用线段连接扫掠点，离盘即断线；空隙表示该读数不在盘上，连线会掩盖此意。
func (ch *chart) paintTrace(p *ui.Painter, d disk, pal Palette, t Trace, i int) {
	pts := traceScreenPoints(d, t.Points)
	if len(pts) < 2 {
		return
	}
	useGradient := t.FreqGradient && len(t.FreqHz) == len(t.Points)
	fmin, fmax := freqSpan(t.FreqHz)
	base := t.Color
	if base.A == 0 {
		base = pal.TraceColor(i)
	}
	w := max(pal.TraceWidth, 0.5)
	if !useGradient {
		path := &ui.Path{}
		for j, sp := range pts {
			if j == 0 {
				path.MoveTo(sp.x, sp.y)
				continue
			}
			path.LineTo(sp.x, sp.y)
		}
		strokePath(p, path, w, base, t.Style)
		ch.paintTraceArrows(p, pts, base, w, t)
		return
	}
	end := pal.Mark
	if end.A == 0 {
		end = pal.Readout
	}
	for j := 1; j < len(pts); j++ {
		tint := traceTintAt(t.FreqHz, pts[j].idx, fmin, fmax)
		c := base.Mix(end, tint)
		seg := &ui.Path{}
		seg.MoveTo(pts[j-1].x, pts[j-1].y).LineTo(pts[j].x, pts[j].y)
		strokePath(p, seg, w, c, t.Style)
	}
	ch.paintTraceArrows(p, pts, base, w, t)
}

type screenPt struct {
	x, y float32
	idx  int
}

func traceScreenPoints(d disk, zs []Z) []screenPt {
	var out []screenPt
	open := true
	for idx, z := range zs {
		g := FromZ(z)
		if !g.Inside() {
			open = true
			continue
		}
		x, y := d.at(g)
		if open {
			out = append(out, screenPt{x: x, y: y, idx: idx})
			open = false
			continue
		}
		out = append(out, screenPt{x: x, y: y, idx: idx})
	}
	return out
}

func freqSpan(freq []float64) (min, max float64) {
	if len(freq) == 0 {
		return 0, 1
	}
	min, max = freq[0], freq[0]
	for _, f := range freq[1:] {
		if f < min {
			min = f
		}
		if f > max {
			max = f
		}
	}
	if max <= min {
		max = min + 1
	}
	return min, max
}

func traceTintAt(freq []float64, idx int, fmin, fmax float64) float32 {
	if idx < 0 || idx >= len(freq) {
		return 0
	}
	t := (freq[idx] - fmin) / (fmax - fmin)
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return float32(t)
}

func (ch *chart) paintTraceArrows(p *ui.Painter, pts []screenPt, c s.Color, w float32, t Trace) {
	if !t.Arrows || len(pts) < 2 {
		return
	}
	every := t.ArrowEvery
	if every <= 0 {
		every = max(1, len(pts)/8)
	}
	size := w * 2.5
	for j := every; j < len(pts); j += every {
		fillArrowhead(p, pts[j-1].x, pts[j-1].y, pts[j].x, pts[j].y, size, c)
	}
	// 步长很少落在末点，而终点方向最要紧；若步长已标该段则跳过，避免重复箭头。
	if n := len(pts); (n-1)%every != 0 {
		fillArrowhead(p, pts[n-2].x, pts[n-2].y, pts[n-1].x, pts[n-1].y, size, c)
	}
}

func fillArrowhead(p *ui.Painter, x0, y0, x1, y1, size float32, c s.Color) {
	angle := math.Atan2(float64(y1-y0), float64(x1-x0))
	ca, sa := float32(math.Cos(angle)), float32(math.Sin(angle))
	tipX, tipY := x1, y1
	backX := tipX - ca*size
	backY := tipY - sa*size
	leftX := backX - sa*size*0.55
	leftY := backY + ca*size*0.55
	rightX := backX + sa*size*0.55
	rightY := backY - ca*size*0.55
	path := &ui.Path{}
	path.MoveTo(tipX, tipY).LineTo(leftX, leftY).LineTo(rightX, rightY).Close()
	p.FillPath(path, c)
}

// paintPoints 绘制单点测量；按需过点绘 VSWR 环，并在旁写点名。
func (ch *chart) paintPoints(p *ui.Painter, pal Palette, d disk) {
	for _, pt := range ch.props.Points {
		g := FromZ(pt.Z)
		if !g.Inside() {
			continue
		}
		c := pt.Color
		if c.A == 0 {
			c = pal.Mark
		}
		if pt.VSWR {
			paintVSWR(p, d, pal, g, c)
		}
		x, y := d.at(g)
		dot := &ui.Path{}
		dot.Circle(x, y, max(pal.Dot, 1)/2)
		p.FillPath(dot, c)
		if pt.Name == "" {
			continue
		}
		// 点名写在预订位置，网格标号已让位，避免半字压入读数区。
		s := nameSlot(d, pal, g, pt.Name)
		s.fig.put(p, s.x, s.y, alignCentre, pal.Text)
	}
}

// nameSlot 返回点名排版：有余量则标在点右，近盘缘则改左侧；与绘制分离以免订位与落笔漂移。
func nameSlot(d disk, pal Palette, g Gamma, name string) slot {
	t := shapeText(name, pal.TextSize)
	x, y := d.at(g)
	off := pal.Dot
	if x+t.width+pal.Dot > d.CX+d.R {
		off = -pal.Dot - t.width
	}
	return slot{x: x + off + t.width/2, y: y - t.ascent/2, fig: t}
}

// vswrSlot 为 VSWR 标号位置：轴上、该比圆环朝开路端过轴处，同印刷图读法。
func vswrSlot(d disk, pal Palette, v, reach float64) slot {
	t := shapeText(figure(v, 2), pal.SmallSize)
	x, y := d.at(Gamma{Re: reach})
	return slot{x: x, y: y - t.ascent - 2, fig: t}
}

// paintReadout 绘指针或键盘请求的读数：自匹配中心至该点的线、过点 VSWR 环，
// 以及角隅数字，避免压在所读网格上。
func (ch *chart) paintReadout(p *ui.Painter, pal Palette, d disk, r ui.Rect) {
	v := ch.view
	if !v.Shown {
		return
	}
	// 绘 Gamma 点本身，开路处无法反读阻抗，跟点走才不至于读数落空。
	g := v.gamma
	x, y := d.at(g)
	paintVSWR(p, d, pal, g, pal.VSWR)

	line := &ui.Path{}
	line.MoveTo(d.CX, d.CY).LineTo(x, y)
	p.StrokePath(line.Cap(ui.ButtCap), max(pal.RingWidth, 0.5), pal.VSWR)

	mark := &ui.Path{}
	mark.Circle(x, y, max(pal.Dot, 1))
	p.StrokePath(mark.Cap(ui.RoundCap), max(pal.MarkWidth, 0.5), pal.Readout)

	z := shapeText(FormatZ(v.Picked), pal.TextSize)
	phase := shapeText(FormatGamma(g), pal.SmallSize)
	pad := pal.TextSize * 0.6
	z.put(p, r.X+pad, r.Y+pad, alignLeft, pal.Readout)
	phase.put(p, r.X+pad, r.Y+pad+z.ascent+2, alignLeft, pal.Text)
	if z0 := ch.props.ReferenceZ0; z0 > 0 {
		ref := shapeText(FormatReferenceZ0(z0), pal.SmallSize)
		ref.put(p, r.X+pad, r.Y+pad+z.ascent+phase.ascent+4, alignLeft, pal.Small)
	}
}

// paintVSWR 过点画 VSWR 圆并在轴上过环处写比值；匹配负载在中心，不画环。
func paintVSWR(p *ui.Painter, d disk, pal Palette, g Gamma, c s.Color) {
	v := g.VSWR()
	ring, ok := VSWRCircle(v)
	if !ok {
		return
	}
	path := &ui.Path{}
	circle(path, d, ring)
	strokePath(p, path, pal.RingWidth, c, pal.VSWRStyle)
	s := vswrSlot(d, pal, v, ring.R)
	s.fig.put(p, s.x, s.y, alignCentre, c)
}
