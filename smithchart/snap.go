package smithchart

import "math"

// Snap 描述指针靠近时吸附到哪。均为 none 时保持原样，仪器用途需要光标下的真实位置。
//
// 两种吸附共用同一阈值：约为最小字号对应的 DIP，近线即认指线，更远即指点。
type Snap struct {
	// Trace 吸附到扫掠线段上最近点，而非单个测量点；扫掠按连线阅读。
	Trace bool
	// Grid 吸附到两族曲线交点，即两标号合读的阻抗。仅搜当前所绘网，
	// 稀疏端不收进密梯；密网交点无标号不吸。导纳网交点单独求，再映回阻抗。
	Grid bool
}

// snapRoom 为仍算「靠近」线或交点的最大偏离（DIP）。
func snapRoom(pal Palette) float32 { return pal.SmallSize }

// snap 在启用吸附时将指针位置拉到最近扫掠或交点。均在图表平面测距，
// 旋转与缩放只改 DIP/单位，不改几何距离，故阈值与大小朝向无关。
//
// 先查扫掠且优先于网格：扫掠是少量线段，网格自交极多，否则会被交点拽离迹线。
func (ch *chart) snap(g Gamma) Gamma {
	d := ch.view.disk
	if d.R <= 0 || (!ch.props.Snap.Trace && !ch.props.Snap.Grid) {
		return g
	}
	room := float64(snapRoom(ch.view.pal)) / float64(d.R)
	if best, ok := ch.snapTrace(g, room); ok {
		return best
	}
	if best, ok := ch.snapCrossings(g, room); ok {
		return best
	}
	return g
}

// snapTrace 返回扫掠上最近点；若有段在 room 内则 ok。按绘制顺序走点，
// 离盘处断开，绝不吸附到未绘线段。
func (ch *chart) snapTrace(g Gamma, room float64) (Gamma, bool) {
	if !ch.props.Snap.Trace {
		return Gamma{}, false
	}
	var best Gamma
	bestd, found := room, false
	for _, tr := range ch.props.Traces {
		var prev Gamma
		open := true
		for _, z := range tr.Points {
			p := FromZ(z)
			if !p.Inside() {
				open = true
				continue
			}
			if !open {
				if d, q := nearLine(prev, p, g); d <= bestd {
					best, bestd, found = q, d, true
				}
			}
			prev, open = p, false
		}
	}
	return best, found
}

// nearLine 返回点到线段的距离与线上最近点。端点钳制：超出首尾测量则拉回端点，
// 不沿虚延长吸附，因图外无数据可读。
func nearLine(a, b, p Gamma) (float64, Gamma) {
	bx, by := b.Re-a.Re, b.Im-a.Im
	ab := bx*bx + by*by
	if ab == 0 {
		return math.Hypot(p.Re-a.Re, p.Im-a.Im), a
	}
	t := ((p.Re-a.Re)*bx + (p.Im-a.Im)*by) / ab
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	q := Gamma{Re: a.Re + t*bx, Im: a.Im + t*by}
	return math.Hypot(p.Re-q.Re, p.Im-q.Im), q
}

// snapCrossings 在所绘网格中找最近交点。阻抗网用指针坐标；导纳网绘于半圈镜像，
// 中心反射保距，故在镜像点搜网再映回，取更近者。
func (ch *chart) snapCrossings(g Gamma, room float64) (Gamma, bool) {
	if !ch.props.Snap.Grid {
		return Gamma{}, false
	}
	best, bestd, found := ch.snapNet(g, room, false)
	if !ch.props.Grid.Admittance {
		return best, found
	}
	over := Gamma{Re: -g.Re, Im: -g.Im}
	q, d, ok := ch.snapNet(over, room, true)
	if ok && (!found || d < bestd) {
		return Gamma{Re: -q.Re, Im: -q.Im}, true
	}
	return best, found
}

// snapNet 在一张网内找最近交点，坐标为该网读数。admittance 为真时搜电导/电纳梯，
// 误用阻抗环会找不存在的曲线。
//
// 电阻环 r 与电抗弧 x 的交即 z=r+jx，故由标号值枚举候选而非解两圆交。
// 环只试到与指针距离；已有更近交点则缩小后续环范围。轴作 x=0 一并尝试。
func (ch *chart) snapNet(g Gamma, room float64, admittance bool) (Gamma, float64, bool) {
	pal, d := ch.view.pal, ch.view.disk
	var rs, xs []float64
	if admittance {
		rs, xs = ch.admittanceResistance(pal, d), ch.admittanceReactance(pal, d)
	} else {
		rs, xs = ch.resistance(pal, d), ch.reactance(pal, d)
	}
	if ch.props.Labels.Axis {
		// 密度函数每次返回新 slice 仍复制一份，因追加 0 属本次搜索私货。
		xs = append(append([]float64{}, xs...), 0)
	}
	var best Gamma
	bestd, found := room, false
	for _, r := range rs {
		c, ok := ResistanceRing(r)
		if !ok {
			continue
		}
		if gap := math.Abs(math.Hypot(g.Re-c.CX, g.Im-c.CY) - c.R); gap > bestd {
			continue
		}
		for _, x := range xs {
			q := FromZ(Z{R: r, X: x})
			if dd := math.Hypot(g.Re-q.Re, g.Im-q.Im); dd <= bestd {
				best, bestd, found = q, dd, true
			}
		}
	}
	return best, bestd, found
}
