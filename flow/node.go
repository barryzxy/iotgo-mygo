package flow

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// rowView is one of a node's rows as the screen shows it: its label, what
// comes after it, and the state its tag reports.
type rowView struct {
	label string
	text  string
	state State
	// tag is what the row reads, its own or the node's, which is how the
	// lamp it wears can ask the same tag again as the values move.
	tag   string
	kind  RowKind
	color style.Color
	trend []float64
}

// nodeView is a node's content worked out once a build, from its own tag and
// its rows'. A screen asks its data here rather than in a paint, which runs
// again for every frame.
type nodeView struct {
	own     State
	state   State
	quality uint8
	rows    []rowView
}

// contentOf asks the data for a node and its
// rows. A row with no tag of its
// own shows the node's, which is how a stage's four lamps can share one
// answer. bg is the canvas the screen sits on, which a faceless node's text
// has to read against.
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

// describe is what a state says in words, for a node's accessible
// description. The screen's own labels come from the app; these do not, so
// the app hands them over as Labels.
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

// about is what a node tells assistive technology about its condition. A
// quality the app marked is the more important fact than the state it was
// marked on: an operator who forced a value wants to hear that, not that
// the lamp is green.
func about(st State, q uint8, l Labels) string {
	if word := qualityWord(q, l); word != "" {
		return word
	}
	return describe(st, l)
}

// buildNode places one node on the canvas. Its outline is painted and asked
// about from the same geometry, so a triangle is only hit where it is
// drawn; its name, rows and lamps are native text, which keeps the theme,
// the tooltip and assistive technology for free.
func (s *screen) buildNode(n Node) {
	box := func() ui.Rect { return nodeRect(n.Box, s.zoomNow()) }
	// condition is what the node's tag says as the screen is drawn, asked
	// again as the count the View keeps moves.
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
	// An answer whose source would not say when it measured it is shown, but
	// shown as see-through, so it reads as an estimate.
	el = el.Style(ui.LiveOpacity(func() float32 {
		if condition().quality == QualityUncertain {
			return 0.6
		}
		return 1
	}))
	// A primitive is only hit where it paints, so the corner a triangle
	// leaves empty belongs to the canvas. A symbol is line art with nothing
	// to fill its box, so its box is what an operator aims at.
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
		// A node takes the keyboard focus, which is what lets Tab walk the
		// parts of a screen and Enter do what a press does without anyone
		// having to reach for the pointer. Only the nodes a screen shows are
		// built, so only they are walked over.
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
		// What a node says follows the tag it reads and the size it is drawn
		// at, so its rows are made again as those move while the node, which
		// the pointer holds and the keyboard walks, stands.
		ui.Dynamic(func() {
			nv := condition()
			s.buildContent(n, nv, np(), s.pal)
		})
	})
}

// buildContent lays a node's name and rows inside it. A frame of a group
// keeps its title at the top and its
// own state to itself, as its parts each
// say theirs; a symbol keeps its name under the art; a stage centers what it
// has.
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

	// TODO(mygo 1.0): .Padding(pad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	body := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(pad, pad, pad, pad), style.Gap(gap))
	switch n.Shape {
	case ShapeGroup:
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
		body.Style(style.Justify(style.Start)).Style(style.Align(style.Start))
	case ShapePath:
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
		body.Style(style.Justify(style.End)).Style(style.Align(style.Center))
	default:
		// TODO(mygo 1.0): .Center is an attribute now: put s.Center(…) in the element's Style, given a signal or a function of the state
		body.Style(style.Align(style.Center), style.Justify(style.Center))
	}
	body.Children(func() {
		if n.Title != "" {
			// TODO(mygo 1.0): .FontSize(title) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(np.Text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			text := ui.Text(n.Title).Style(style.FontSize(title), style.TextColor(np.Text), style.TextAlign(style.Center))
			if n.Shape == ShapeGroup {
				// A frame's name is written across the top of it, as a
				// legend is, rather than beside the parts it holds.
				// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
				text = text.Style(style.Width(style.Fill))
			}
		}
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch {
		case n.RowLayout == RowBracket && len(nv.rows) > 1:
			// The bracket and the shares under it are laid over the whole
			// inside of the frame, so a frame that is not stretched by its
			// parent still asks for its full width.
			// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Key("rows").Style(style.Width(style.Fill), style.Gap(gap)).Children(func() {
				line := max(1, round(pal.PipeWidth*zoom*0.5))
				// TODO(mygo 1.0): .Height(round(dot * 2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Key("bracket").Style(style.Width(style.Fill), style.Height(round(dot*2))).Draw(func(p *ui.Painter, r ui.Rect) {
					for _, seg := range bracketSegs(r.W, r.H, len(nv.rows)) {
						p.Line(r.X+seg[0], r.Y+seg[1], r.X+seg[2], r.Y+seg[3], line, pal.Pipe)
					}
				})
				// Each item takes an equal share of the width, which is
				// what puts the ticks of the bracket over them.
				ui.Row().Key("row").Children(func() {
					for i, r := range nv.rows {
						cell := ui.Box().Key(-i-1).Style(style.Grow(1), style.MinWidth(0))
						cell.Children(func() { s.buildRow(i, r, row, gap, dot, pal, true) })
					}
				})
			})
		case n.RowLayout == RowGrid && len(nv.rows) > 1:
			// The rows go over as many columns as the node's width holds, so a
			// node with more of them than its width can lay in a line keeps
			// them inside its own frame instead of pushing text over whatever
			// stands beside it.
			widths := make([]float32, len(nv.rows))
			for i, r := range nv.rows {
				widths[i] = rowWidth(r, row, gap, dot)
			}
			cols := gridColumns(widths, box.W-pad*2, gap*2)
			// TODO(mygo 1.0): .Gap(gap * 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Key("rows").Style(style.Width(style.Fill), style.Gap(gap*2), style.Align(style.Start)).Children(func() {
				for col := range cols {
					// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
		// TODO(mygo 1.0): .Left(x) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		stateDot("own", func() State { return stateOf(s.valuesNow().value(n.Tag)) }, pal, dot).Style(style.Position(style.Absolute), style.Left(x), style.Top(y))
	}
	if marks(nv.quality) {
		// The badge keeps clear of the lamp, so a node whose source is down
		// or whose value was forced by a hand says both from corners of its
		// own.
		size := max(7, round(dot*1.7))
		var taken []Point
		if lamp != (Point{}) {
			taken = []Point{lamp}
		}
		x, y := markAt(&n, ui.Rect{W: box.W, H: box.H}, radius, size, pad, taken...)
		// TODO(mygo 1.0): .Left(x) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		qualityMark(nv.quality, pal, size).Style(style.Position(style.Absolute), style.Left(x), style.Top(y))
	}
}

// qualityMark is the badge a value that is not what the plant measured
// wears: a few slanted lines over a small
// square, in the color of why it is
// marked. It says "this number came from somewhere else" without taking
// the number away.
func qualityMark(q uint8, pal Palette, size float32) ui.Element {
	color := pal.Accent
	switch q {
	case QualityBad:
		color = pal.TextMuted
	case QualityMasked:
		color = pal.StateWarn
	}
	line := max(1, round(size/6))
	// TODO(mygo 1.0): .Border(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(color.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Key("quality").Style(style.Width(size), style.Height(size)).Style(style.BorderWidth(line), style.BorderColor(color), style.Background(color.Alpha(0.12))).
		Draw(func(p *ui.Painter, r ui.Rect) {
			right, bottom := r.X+r.W, r.Y+r.H
			p.Line(r.X, bottom, right, r.Y, line, color)
			p.Line(r.X, r.Y+r.H/2, r.X+r.W/2, r.Y, line, color)
			p.Line(r.X+r.W/2, bottom, right, r.Y+r.H/2, line, color)
		})
}

// buildRow is one line of a node's list:
// a lamp and its label, or its label
// and the number or word its tag reports
// at the other end. Side by side puts
// the lamp first and lets the label keep
// its own width, as the columns of a
// grid do.
func (s *screen) buildRow(i int, r rowView, size, gap, dot float32, pal Palette, compact bool) {
	line := ui.Row().Key(i).Style(style.Gap(gap), style.Align(style.Center))
	if !compact {
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
		line = line.Style(style.Width(style.Fill))
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if r.kind == RowIndicator {
		line.Children(func() {
			stateDot("dot", func() State { return stateOf(s.valuesNow().value(r.tag)) }, pal, dot)
			// TODO(mygo 1.0): .TextColor(r.color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(r.label).Style(style.FontSize(size), style.TextColor(r.color))
		})
		return
	}
	// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
	line.Style(style.Justify(style.SpaceBetween)).Children(func() {
		// TODO(mygo 1.0): .TextColor(r.color.Alpha(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(r.label).Style(style.FontSize(size), style.TextColor(r.color.Alpha(0.75)), style.Grow(1), style.MinWidth(0))
		if r.kind == RowTrend {
			trendMark(r.trend, size, r.color)
		}
		// TODO(mygo 1.0): .TextColor(r.color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(r.text).Style(style.FontSize(size), style.TextColor(r.color), style.NoWrap(true))
	})
}

// stateDot is a lamp: its color eases to what the tag says, an alarm
// breathes rather than sits there, and a fine edge of its own keeps it from
// running into whatever it sits on — dark on a light face, as the reference
// screens edge their red hearts. at is the state as the tag reports it,
// asked again as the values behind it move, which is what the color eases
// between rather than a value fixed when the lamp was made.
func stateDot(key any, at func() State, pal Palette, size float32) ui.Element {
	d := ui.Box().Key(key).Style(style.Width(size), style.Height(size)).Style(style.Radius(size / 2))
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	d = d.Style(style.Background(ui.AnimateColorTo(func() style.Color { return pal.StateColor(at()) }, ui.Snappy).Get), style.BorderWidth(max(1, round(size/12))), style.BorderColor(pal.DotBorder))
	st := at()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if st == StateAlarm || st == StateFault {
		// An alarm breathes to be noticed; a fault, whose color is already
		// the alarm's mixed with the warning's, flashes quicker than it.
		period := 1200 * time.Millisecond
		if st == StateFault {
			period = 700 * time.Millisecond
		}
		// The breath is the loop's own: the dot follows it as it runs, and
		// the loop ends when the node's element does.
		pulse := ui.Loop(period, ui.Bounce(ui.EaseInOut))
		d = d.Style(ui.LiveOpacity(func() float32 { return 0.55 + 0.45*pulse.Get() }))
	}
	return d
}
