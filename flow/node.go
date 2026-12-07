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
		rv := rowView{label: r.Label, kind: r.Kind, state: st, color: pal.Row(r.Style, np)}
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
func (s *screen) buildNode(n Node, nv nodeView, pal Palette) ui.Element {
	zoom := s.zoom
	box := nodeRect(n.Box, zoom)
	np := pal.Node(n.Style, n.Shape, s.bg)
	border, width := np.Border, np.BorderWidth*zoom
	switch nv.state {
	case StateWarn, StateAlarm, StateFault:
		border = pal.StateColor(nv.state)
	}
	if s.view.Selected == n.ID {
		border, width = pal.Accent, width*2
	}
	radius := np.Radius * zoom
	// TODO(mygo 1.0): .Left(box.X) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Top(box.Y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Box().Key(n.ID).Style(style.Position(style.Absolute), style.Left(box.X), style.Top(box.Y)).Style(style.Width(box.W), style.Height(box.H)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			shapeFor(&n, r, radius).paint(p, np.Fill, border, width)
		})
	if nv.quality == QualityUncertain {
		// An answer whose source would not say when it measured it is shown,
		// but shown as see-through, so it reads as an estimate.
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		el = el.Style(ui.LiveOpacity(0.6))
	}
	// A primitive is only hit where it paints, so the corner a triangle
	// leaves empty belongs to the canvas. A symbol is line art with nothing
	// to fill its box, so its box is what an operator aims at.
	if n.Shape != ShapePath {
		el = el.HitTest(func(x, y float32, r ui.Rect) bool {
			return shapeFor(&n, r, radius).contains(x, y)
		})
	}
	// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
	el = el.Role(ui.RoleGroup).Label(n.Title).Description(about(nv.state, nv.quality, s.labels)).Style(style.Cursor(style.CursorPointer)).
		// A node takes the keyboard focus, which is what lets Tab walk the
		// parts of a screen and Enter do what a press does without anyone
		// having to reach for the pointer. Only the nodes a screen shows are
		// built, so only they are walked over.
		Focusable().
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
	el.Children(func() { s.buildContent(n, nv, np, pal) })
	return el
}

// buildContent lays a node's name and rows inside it. A frame of a group
// keeps its title at the top and its
// own state to itself, as its parts each
// say theirs; a symbol keeps its name under the art; a stage centers what it
// has.
func (s *screen) buildContent(n Node, nv nodeView, np nodePaint, pal Palette) {
	zoom := s.zoom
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
		stateDot("own", nv.own, pal, dot).Style(style.Position(style.Absolute), style.Left(x), style.Top(y))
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
			stateDot("dot", r.state, pal, dot)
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

// rowWidth is what a row asks for across: its lamp and its label set beside
// it, or its label and the number or
// word its tag reports at the other end.
// The words are measured as they are drawn, at the size the node's rows are
// set in, which is what tells a grid how many columns its node can hold.
func rowWidth(r rowView, size, gap, dot float32) float32 {
	c := ui.Current()
	// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
	label, _ := c.MeasureText(0, ui.Span{Text: r.label, Style: style.FontSize(size)})
	if r.kind == RowIndicator {
		return dot + gap + label
	}
	value, _ := c.MeasureText(0, ui.Span{Text: r.text, Style: style.FontSize(size)})
	w, _ := trendSize(size)
	if r.kind == RowTrend {
		return label + gap + w + gap + value
	}
	return label + gap + value
}

// gridColumns is how many columns a node's rows are spread over: as many as
// the widest of them fits side by side across the width the node has, and
// never more than there are rows to fill.
// A row wider than its node on its
// own still gets a column of its own, where its label wraps rather than the
// screen be pushed out sideways.
func gridColumns(widths []float32, width, gap float32) int {
	if len(widths) == 0 {
		return 1
	}
	widest := widths[0]
	for _, w := range widths[1:] {
		widest = max(widest, w)
	}
	if widest <= 0 || width <= 0 {
		return len(widths)
	}
	room := int((width + gap) / (widest + gap))
	return min(max(room, 1), len(widths))
}

// markAt is where a mark of that size sits inside a node: the first corner
// the shape actually paints, so a stage's lamp is on the stage rather than
// in the empty corner its bounding box leaves. What is already placed is
// given as taken, and a spot that would
// be drawn on top of it is passed
// over: a rhombus paints no corner and keeps its marks toward the middle,
// where two of them would otherwise sit on each other; a symbol is line art
// with no face at all, and sets what
// it wears on the ink nearest a corner.
func markAt(n *Node, r ui.Rect, radius, size, pad float32, taken ...Point) (float32, float32) {
	topLeft := Point{X: r.X + pad, Y: r.Y + pad}
	if n.Shape == ShapePath {
		sy := symbolPath(n.SVG)
		pins := []Point{topLeft, {X: r.X + r.W - pad, Y: r.Y + r.H - pad}}
		for _, target := range pins {
			x, y := target.X, target.Y
			if sy != nil {
				f := fitSymbol(n.SVGBox, sy.Box(), r)
				ink, inkY := sy.near(f, x, y)
				x, y = min(max(ink-size/2, r.X), r.X+r.W-size), min(max(inkY-size/2, r.Y), r.Y+r.H-size)
			}
			if !covers(size, Point{X: x, Y: y}, taken) {
				return x, y
			}
		}
		return pins[len(pins)-1].X, pins[len(pins)-1].Y
	}
	shape := shapeFor(n, r, radius)
	// The corners first, in the order a screen reads them, then the places
	// a shape with no corners to paint still covers: two toward the middle,
	// then the middle of each edge.
	edge := func(x, y float32) Point { return Point{X: x - size/2, Y: y - size/2} }
	spots := []Point{
		{X: r.X + r.W - pad - size, Y: r.Y + pad},
		topLeft,
		{X: r.X + r.W - pad - size, Y: r.Y + r.H - pad - size},
		{X: r.X + pad, Y: r.Y + r.H - pad - size},
		{X: r.X + r.W*0.33, Y: r.Y + r.H*0.33},
		{X: r.X + r.W*0.63, Y: r.Y + r.H*0.63},
		edge(r.X+r.W/2, r.Y+pad+size/2),
		edge(r.X+r.W/2, r.Y+r.H-pad-size/2),
		edge(r.X+pad+size/2, r.Y+r.H/2),
		edge(r.X+r.W-pad-size/2, r.Y+r.H/2),
	}
	fallback := topLeft
	found := false
	for _, p := range spots {
		if !shape.contains(p.X, p.Y) {
			continue
		}
		if !found {
			fallback, found = p, true
		}
		if !covers(size, p, taken) {
			return p.X, p.Y
		}
	}
	return fallback.X, fallback.Y
}

// covers reports whether a mark of that size would be drawn on top of one
// that is already there.
func covers(size float32, at Point, taken []Point) bool {
	for _, p := range taken {
		if dx := at.X - p.X; dx > -size && dx < size {
			if dy := at.Y - p.Y; dy > -size && dy < size {
				return true
			}
		}
	}
	return false
}

// bracketSegs is the branch line over a bracketed row: a riser down the
// middle from whatever the frame is checking, a span across the items it
// joins, and a tick down to each of them. The items share the width equally,
// so their centers are where the row puts them.
func bracketSegs(w, h float32, items int) [][4]float32 {
	if items < 2 || w <= 0 || h <= 0 {
		return nil
	}
	mid := h / 2
	share := w / float32(items)
	at := func(i int) float32 { return (float32(i) + 0.5) * share }
	out := [][4]float32{{w / 2, 0, w / 2, mid}, {at(0), mid, at(items - 1), mid}}
	for i := 0; i < items; i++ {
		out = append(out, [4]float32{at(i), mid, at(i), h})
	}
	return out
}

// stateDot is a lamp: its color eases to what the tag says, an alarm
// breathes rather than sits there, and a fine edge of its own keeps it from
// running into whatever it sits on — dark on a light face, as the reference
// screens edge their red hearts.
func stateDot(key any, st State, pal Palette, size float32) ui.Element {
	d := ui.Box().Key(key).Style(style.Width(size), style.Height(size)).Style(style.Radius(size / 2))
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	d = d.Style(style.Background(ui.AnimateColorTo(func() style.Color { return pal.StateColor(st) }, ui.Snappy).Get)).Style(style.BorderWidth(max(1, round(size/12))), style.BorderColor(pal.DotBorder))
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if st == StateAlarm || st == StateFault {
		// An alarm breathes to be noticed; a fault, whose color is already
		// the alarm's mixed with the warning's, flashes quicker than it.
		period := 1200 * time.Millisecond
		if st == StateFault {
			period = 700 * time.Millisecond
		}
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		d = d.Style(ui.LiveOpacity(0.55 + 0.45*d.Loop("pulse", period, ui.Bounce(ui.EaseInOut))))
	}
	return d
}
