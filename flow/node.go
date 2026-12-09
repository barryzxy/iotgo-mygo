package flow

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// rowView 是屏上节点一行：标签、后续内容及 tag 所报状态。
type rowView struct {
	label string
	text  string
	state State
	// tag 为该行读取的 tag（自有或节点 tag），灯可随值更新再问同一 tag。
	tag   string
	kind  RowKind
	color style.Color
	trend []float64
}

// nodeView 是一次构建算出的节点内容，来自节点与各行的 tag。画面在此取数而非 paint 内，paint 每帧可多次运行。
type nodeView struct {
	own     State
	state   State
	quality uint8
	rows    []rowView
}

// contentOf 向数据源查询节点与其行。行无自有 tag 时显示节点的，使四级四个灯可共享一答。bg 为画面画布，无面节点文字须对其可读。
func contentOf(n *Node, pal Palette, v *values, bg style.Color) nodeView {
	np := pal.Node(n.Style, n.Shape, bg)
	self := v.value(n.Tag)
	own := stateOf(self)
	out := nodeView{own: own, state: own, quality: self.Quality}
	states := make([]State, 0, len(n.Rows))
	for _, r := range n.Rows {
		tag := r.Tag
		if tag == "" {
			tag = n.Tag
		}
		val := v.value(tag)
		st := stateOf(val)
		states = append(states, st)
		rv := rowView{label: r.Label, kind: r.Kind, state: st, tag: tag, color: pal.Row(r.Style, np)}
		switch r.Kind {
		case RowValue:
			rv.text = number(val, r.Format, r.Unit)
		case RowTrend:
			rv.text = number(val, r.Format, r.Unit)
			rv.trend = r.Trend
		case RowText:
			if val.Valid && val.Text != "" {
				rv.text = val.Text
			} else {
				rv.text = "--"
			}
		}
		out.rows = append(out.rows, rv)
	}
	out.state = worstState(own, states)
	return out
}

// describe 为状态的文字表述，供节点可访问描述。画面自有标签由应用提供；此处不由，应用以 Labels 传入。
func describe(st State, l Labels) string {
	switch st {
	case StateOff:
		return l.Off
	case StateOn:
		return l.Running
	case StateWarn:
		return l.Warning
	case StateAlarm:
		return l.Alarm
	case StateFault:
		return l.Fault
	}
	return l.NoData
}

// about 为节点向辅助技术自述的状况。应用标记的品质比其上的状态更重要：强置值应听到强置而非灯绿。
func about(st State, q uint8, l Labels) string {
	if word := qualityWord(q, l); word != "" {
		return word
	}
	return describe(st, l)
}

// buildNode 在画布上放置一节点。轮廓绘制与命中同一几何，三角只在绘制处可点；名、行与灯为原生文本，自带 theme、tooltip 与可访问性。
func (s *screen) buildNode(n Node) {
	box := func() ui.Rect { return nodeRect(n.Box, s.zoomNow()) }
	// condition 为绘制时 tag 所答，View 计数变化时重问。
	condition := func() nodeView {
		at := n
		return contentOf(&at, s.pal, s.valuesNow(), s.bg)
	}
	np := func() nodePaint { return s.pal.Node(n.Style, n.Shape, s.bg) }
	el := ui.Box().Key(n.ID).Style(style.Position(style.Absolute)).
		Style(style.Left(func() float32 { return box().X }), style.Top(func() float32 { return box().Y }),
			style.Width(func() float32 { return box().W }), style.Height(func() float32 { return box().H })).
		Draw(func(p *ui.Painter, r ui.Rect) {
			face := np()
			border, width := face.Border, face.BorderWidth*s.zoom
			switch st := condition().state; st {
			case StateWarn, StateAlarm, StateFault:
				border = s.pal.StateColor(st)
			}
			if s.view.Selected == n.ID {
				border, width = s.pal.Accent, width*2
			}
			shapeFor(&n, r, face.Radius*s.zoom).paint(p, face.Fill, border, width)
		})
	s.shown[n.ID] = el
	// 源未提供测量时刻的答案仍显示，但半透明，读作估计值。
	el = el.Style(ui.LiveOpacity(func() float32 {
		if condition().quality == QualityUncertain {
			return 0.6
		}
		return 1
	}))
	// 基元仅命中绘制处，三角空角归画布。符号线稿无填充，按框瞄准。
	if n.Shape != ShapePath {
		el = el.HitTest(func(x, y float32, r ui.Rect) bool {
			return shapeFor(&n, r, np().Radius*s.zoom).contains(x, y)
		})
	}
	el = el.Role(ui.RoleGroup).Label(n.Title).
		Description(func() string {
			nv := condition()
			return about(nv.state, nv.quality, s.labels)
		}).
		Style(style.Cursor(style.CursorPointer)).
		// 节点可获键盘焦点，Tab 可走屏内部件，Enter 同按。仅显示节点被构建，故仅它们入 Tab 序。
		Focusable().
		OnHover(func(in bool) { s.enterNode(n, in) }).
		OnClick(func() {
			s.view.Select(n.ID)
			if fn := s.props.OnNodeClick; fn != nil {
				fn(nodeRefOf(n))
			}
		})
	if fn := s.props.Tooltip; fn != nil {
		if tip := fn(n); tip != "" {
			el = el.Tooltip(tip)
		}
	}
	el.Children(func() {
		// 节点内容随 tag 与绘制尺寸变，行在 Dynamic 内重做，节点元素本身保持供指针与键盘。
		ui.Dynamic(func() {
			nv := condition()
			s.buildContent(n, nv, np(), s.pal)
		})
	})
}

// buildContent 在节点内排列名称与行。组框标题在上且自有状态不归并子项；符号名在图下；级居中排内容。
func (s *screen) buildContent(n Node, nv nodeView, np nodePaint, pal Palette) {
	zoom := s.zoomNow()
	box := nodeRect(n.Box, zoom)
	radius := np.Radius * zoom
	title := round(pal.TitleSize * zoom)
	if n.TitleSize > 0 {
		title = round(n.TitleSize * zoom)
	}
	row := round(pal.RowSize * zoom)
	gap := max(2, round(row*0.35))
	pad := max(3, round(row*0.6))
	dot := round(pal.DotSize * zoom)

	body := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(pad, pad, pad, pad), style.Gap(gap))
	switch n.Shape {
	case ShapeGroup:
		body.Style(style.Justify(style.Start)).Style(style.Align(style.Start))
	case ShapePath:
		body.Style(style.Justify(style.End)).Style(style.Align(style.Center))
	default:
		body.Style(style.Align(style.Center), style.Justify(style.Center))
	}
	body.Children(func() {
		if n.Title != "" {
			text := ui.Text(n.Title).Style(style.FontSize(title), style.TextColor(np.Text), style.TextAlign(style.Center))
			if n.Shape == ShapeGroup {
				// 框名横贯顶部，如图例，而非挤在子项旁。
				text = text.Style(style.Width(style.Fill))
			}
		}
		switch {
		case n.RowLayout == RowBracket && len(nv.rows) > 1:
			// 括号与下属均分铺满城框内宽，父级未撑开时仍要满宽。
			ui.Column().Key("rows").Style(style.Width(style.Fill), style.Gap(gap)).Children(func() {
				line := max(1, round(pal.PipeWidth*zoom*0.5))
				ui.Box().Key("bracket").Style(style.Width(style.Fill), style.Height(round(dot*2))).Draw(func(p *ui.Painter, r ui.Rect) {
					for _, seg := range bracketSegs(r.W, r.H, len(nv.rows)) {
						p.Line(r.X+seg[0], r.Y+seg[1], r.X+seg[2], r.Y+seg[3], line, pal.Pipe)
					}
				})
				// 各项均分宽，使括号刻度对准它们。
				ui.Row().Key("row").Children(func() {
					for i, r := range nv.rows {
						cell := ui.Box().Key(-i-1).Style(style.Grow(1), style.MinWidth(0))
						cell.Children(func() { s.buildRow(i, r, row, gap, dot, pal, true) })
					}
				})
			})
		case n.RowLayout == RowGrid && len(nv.rows) > 1:
			// 行按节点宽度尽可能多列，避免挤破旁邻。
			widths := make([]float32, len(nv.rows))
			for i, r := range nv.rows {
				widths[i] = rowWidth(r, row, gap, dot)
			}
			cols := gridColumns(widths, box.W-pad*2, gap*2)
			ui.Row().Key("rows").Style(style.Width(style.Fill), style.Gap(gap*2), style.Align(style.Start)).Children(func() {
				for col := range cols {
					cell := ui.Column().Key(-col-1).Style(style.Grow(1), style.MinWidth(0), style.Gap(gap))
					cell.Children(func() {
						for i := col; i < len(nv.rows); i += cols {
							s.buildRow(i, nv.rows[i], row, gap, dot, pal, true)
						}
					})
				}
			})
		default:
			for i, r := range nv.rows {
				s.buildRow(i, r, row, gap, dot, pal, false)
			}
		}
	})
	lamp := Point{}
	if n.Tag != "" && n.Shape != ShapeGroup {
		x, y := markAt(&n, ui.Rect{W: box.W, H: box.H}, radius, dot, pad)
		lamp = Point{X: x, Y: y}
		stateDot("own", func() State { return stateOf(s.valuesNow().value(n.Tag)) }, pal, dot).Style(style.Position(style.Absolute), style.Left(x), style.Top(y))
	}
	if marks(nv.quality) {
		// 徽章避开灯，源故障或强置时两角各说一事。
		size := max(7, round(dot*1.7))
		var taken []Point
		if lamp != (Point{}) {
			taken = []Point{lamp}
		}
		x, y := markAt(&n, ui.Rect{W: box.W, H: box.H}, radius, size, pad, taken...)
		qualityMark(nv.quality, pal, size).Style(style.Position(style.Absolute), style.Left(x), style.Top(y))
	}
}

// qualityMark 为非实测值佩戴的徽章：小方块上几条斜线，色随标记原因，表示数字来自别处却不抹掉数字。
func qualityMark(q uint8, pal Palette, size float32) ui.Element {
	color := pal.Accent
	switch q {
	case QualityBad:
		color = pal.TextMuted
	case QualityMasked:
		color = pal.StateWarn
	}
	line := max(1, round(size/6))
	return ui.Box().Key("quality").Style(style.Width(size), style.Height(size)).Style(style.BorderWidth(line), style.BorderColor(color), style.Background(color.Alpha(0.12))).
		Draw(func(p *ui.Painter, r ui.Rect) {
			right, bottom := r.X+r.W, r.Y+r.H
			p.Line(r.X, bottom, right, r.Y, line, color)
			p.Line(r.X, r.Y+r.H/2, r.X+r.W/2, r.Y, line, color)
			p.Line(r.X+r.W/2, bottom, right, r.Y+r.H/2, line, color)
		})
}

// buildRow 为节点列表一行：灯与标签，或标签与对端数字/文字。并排时灯在前，标签自宽，同网格列。
func (s *screen) buildRow(i int, r rowView, size, gap, dot float32, pal Palette, compact bool) {
	line := ui.Row().Key(i).Style(style.Gap(gap), style.Align(style.Center))
	if !compact {
		line = line.Style(style.Width(style.Fill))
	}
	if r.kind == RowIndicator {
		line.Children(func() {
			stateDot("dot", func() State { return stateOf(s.valuesNow().value(r.tag)) }, pal, dot)
			ui.Text(r.label).Style(style.FontSize(size), style.TextColor(r.color))
		})
		return
	}
	line.Style(style.Justify(style.SpaceBetween)).Children(func() {
		ui.Text(r.label).Style(style.FontSize(size), style.TextColor(r.color.Alpha(0.75)), style.Grow(1), style.MinWidth(0))
		if r.kind == RowTrend {
			trendMark(r.trend, size, r.color)
		}
		ui.Text(r.text).Style(style.FontSize(size), style.TextColor(r.color), style.NoWrap(true))
	})
}

// stateDot 为状态灯：颜色缓动到 tag 所述，报警呼吸而非静止，细边与底下分离——亮面暗边如参考屏红心。at 随值移动重问，颜色在间缓动而非建灯时固定。
func stateDot(key any, at func() State, pal Palette, size float32) ui.Element {
	d := ui.Box().Key(key).Style(style.Width(size), style.Height(size)).Style(style.Radius(size / 2))
	d = d.Style(style.Background(ui.AnimateColorTo(func() style.Color { return pal.StateColor(at()) }, ui.Snappy).Get), style.BorderWidth(max(1, round(size/12))), style.BorderColor(pal.DotBorder))
	st := at()
	if st == StateAlarm || st == StateFault {
		// 报警慢呼吸引人注意；故障色已混警色与警告色，闪得更快。
		period := 1200 * time.Millisecond
		if st == StateFault {
			period = 700 * time.Millisecond
		}
		// 呼吸由 loop 驱动，随节点元素结束而停。
		pulse := ui.Loop(period, ui.Bounce(ui.EaseInOut))
		d = d.Style(ui.LiveOpacity(func() float32 { return 0.55 + 0.45*pulse.Get() }))
	}
	return d
}
