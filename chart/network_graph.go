package chart

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// Edge links two nodes by index.
type Edge struct{ From, To int }

// NetworkGraphOptions tune a NetworkGraph.
type NetworkGraphOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
}

// NetworkGraph rings nodes joined by edges; nodes drag.
func NetworkGraph(label string, nodes []string, edges []Edge, at *int, o NetworkGraphOptions) ui.Element {
	c := ui.Current()
	named("NetworkGraph", label, nodes)
	n := len(nodes)
	for _, e := range edges {
		if e.From < 0 || e.From >= n || e.To < 0 || e.To >= n || e.From == e.To {
			panic(fmt.Sprintf("chart: NetworkGraph %q edges need two known nodes", label))
		}
	}
	chosen("NetworkGraph", label, at, n)
	picked := sel(at)
	t := ui.Untrack(c.Theme)
	ring := func() [][2]float32 {
		out := make([][2]float32, n)
		for i := range out {
			x, y := mc.Polar(0.5, 0.5, 0.38*unit(n > 1), 2*math.Pi*float64(i)/float64(n))
			out[i] = [2]float32{x, y}
		}
		return out
	}
	root := ui.Column().Style(s.Width(s.Fill))
	// The layout rebuilds only when the host swaps in a different node list,
	// which the poll below notices; drags and arrow nudges ride on each node's
	// own offset pose instead, so they never rebuild anything.
	version := ui.NewSignal(0)
	last := n
	var poll func()
	poll = func() {
		if n != last {
			last = n
			version.Set(last)
		}
		c.After(16*time.Millisecond, poll)
	}
	c.After(16*time.Millisecond, poll)
	// landed notes a node coming to rest: the ink and edge draws read their
	// signals themselves, so nothing must be rebuilt here. Moving a node is the
	// user editing the graph, so the root reports a change even though no
	// choice moved.
	landed := func(i int) {
		sound.Play(sound.Drop)
		kit.Log("NetworkGraph", "moved", "index", i)
		root.SetChanged()
	}
	return root.Children(func() {
		plot(label, mc.Axes{}, o.Height, func(area ui.Element) {
			g, ramp := growth(), rampOf()
			kit.Settle(area, []float32{0, 0}, func() []float32 {
				r := area.LayoutBounds()
				return []float32{r.W, r.H}
			})
			ui.Dynamic(func() {
				version.Get()
				ps := ring()
				// offs outlive each node's place: Draggable writes them as the
				// pointer drags and a release leaves them where the node rests,
				// and setting one moves the node as well. A press that drags a
				// node is no click, so OnClick can pick unconditionally.
				offs := make([]*ui.Signal[ui.Point], n)
				// Edges paint under the nodes, from the places plus the poses
				// the nodes actually show at.
				board := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))
				// The edge's ink depends on the choice, and the board reads it while
				// painting, which wakes no signal: an effect carries a pick into the
				// board's repaints, as the one below does a node's pose.
				ui.Effect(func() { picked.Get(); board.Repaint() })
				board.Draw(func(p *ui.Painter, r ui.Rect) {
					// Painting reads without following: the effects above are what
					// ask for this frame, so both readings are peeks.
					at := picked.Peek()
					for _, e := range edges {
						ink := s.Palette.Border
						if at == e.From || at == e.To {
							ink = s.Palette.Accent
						}
						from, to := offs[e.From].Peek(), offs[e.To].Peek()
						var line ui.Path
						line.MoveTo(mc.X(r, ps[e.From][0])+from.X, mc.Y(r, ps[e.From][1])+from.Y).
							LineTo(mc.X(r, ps[e.To][0])+to.X, mc.Y(r, ps[e.To][1])+to.Y)
						p.StrokePath(line.Trim(0, ramp(p)), 1.5, ink)
					}
				})
				for i, name := range nodes {
					nodeAt := i
					offs[nodeAt] = ui.NewSignal(ui.Point{})
					// A paint-time read wakes no signal, so an effect carries
					// each node's pose into the edge board's repaints.
					ui.Effect(func() { offs[nodeAt].Get(); board.Repaint() })
					// The node carries the drag, and the label under it takes the
					// same offset as a pose: the two go where the pointer puts
					// them, and nothing rebuilds. A box over the whole area for
					// each node would take every press, so only the topmost node
					// could be dragged; what the pointer is after is the node's
					// own face.
					// Draggable reads the signal's bindings, so it goes to rest
					// with the same spring an app would use.
					// The node swells with the growth, so its size is read when
					// the box is styled; mc.Point takes a plain number.
					d := t.Space(4)
					size := func() float32 { return d * g.Get() }
					node := mc.Point(ps[nodeAt][0], ps[nodeAt][1], d, d).
						Style(s.Width(size), s.Height(size), s.Radius(999)).
						Draggable(offs[nodeAt], ui.DraggableOptions{Animation: ui.Snappy, OnSettle: func(ui.Point) { landed(nodeAt) }}).
						Focusable().Label(name).Tooltip(name).Key(name)
					for _, k := range []struct {
						key    ui.Key
						fx, fy float32
					}{{ui.KeyLeft, -0.03, 0}, {ui.KeyRight, 0.03, 0}, {ui.KeyUp, 0, 0.03}, {ui.KeyDown, 0, -0.03}} {
						key, fx, fy := k.key, k.fx, k.fy
						node.OnShortcut(0, key, func() {
							b := area.LayoutBounds()
							if b.W <= 0 || b.H <= 0 {
								return
							}
							// Nudge through the pose, the same route a drag
							// takes: no rebuild, so focus stays on the node.
							at := offs[nodeAt].Peek()
							x := max(0.04*b.W, min(0.96*b.W, at.X+fx*b.W))
							y := max(0.04*b.H, min(0.96*b.H, at.Y+fy*b.H))
							offs[nodeAt].Set(ui.Point{X: x, Y: y})
							landed(nodeAt)
						})
					}
					// A press that drags the node is no click, so picking
					// needs no guard against a finished drag.
					node.OnClick(func() { choose(root, picked, nodeAt, "NetworkGraph") })
					hover := ui.NewSignal(false)
					node.OnHover(func(in bool) { hover.Set(in) })
					// Ink dims the others while one is picked; the border
					// lights on hover or pick. Both are bindings that read
					// the signals, so a pick or a hover rides through
					// without a rebuild.
					ink := ui.AnimateColorTo(func() s.Color {
						ink := tone(t, nodeAt)
						if at := picked.Get(); at >= 0 && at != nodeAt {
							ink = ink.Alpha(0.4)
						}
						return ink
					}, ui.Snappy)
					node.Style(s.BorderWidth(2), s.BorderColor(func() s.Color {
						if hover.Get() || picked.Get() == nodeAt {
							return s.Palette.Text.Alpha(0.6)
						}
						return s.Color{}
					}), s.Background(ink.Get))
					mc.Anchor(ps[nodeAt][0], ps[nodeAt][1], s.Center, s.Start, func() {
						// The label rides the drag as a pose of its own, reading
						// the same offset the node's Draggable writes.
						kit.Muted(name).Style(
							s.NoWrap(true),
							s.FontSize(t.Rem(0.75)),
							s.Margin(d/2+t.Space(1), 0, 0, 0),
							s.X(func() float32 { return offs[nodeAt].Get().X }),
							s.Y(func() float32 { return offs[nodeAt].Get().Y }),
						).Style(ui.LiveOpacity(g))
					})
				}
			})
		})
	})
}
