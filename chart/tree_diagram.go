package chart

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// TreeDiagramOptions tune a TreeDiagram.
type TreeDiagramOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
}

// branch is one TreeDiagram node, flattened in order.
type branch struct {
	name               string
	depth, top, parent int
	x                  float32
}

// TreeDiagram links nodes as boxes; at indexes nodes.
func TreeDiagram(label string, roots []Node, at *int, o TreeDiagramOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(roots) == 0 {
		panic("chart: TreeDiagram needs a label and nodes")
	}
	var nodes []branch
	leaves, deepest := 0, 0
	var lay func(ns []Node, depth, top, parent int) []float32
	lay = func(ns []Node, depth, top, parent int) []float32 {
		var xs []float32
		for i, n := range ns {
			if n.Name == "" {
				panic(fmt.Sprintf("chart: TreeDiagram %q nodes need names", label))
			}
			if depth == 0 {
				top = i
			}
			id := len(nodes)
			nodes = append(nodes, branch{name: n.Name, depth: depth, top: top, parent: parent})
			deepest = max(deepest, depth)
			if kids := lay(n.Children, depth+1, top, id); len(kids) > 0 {
				nodes[id].x = (kids[0] + kids[len(kids)-1]) / 2
			} else {
				nodes[id].x = float32(leaves) + 0.5
				leaves++
			}
			xs = append(xs, nodes[id].x)
		}
		return xs
	}
	lay(roots, 0, 0, -1)
	chosen("TreeDiagram", label, at, len(nodes))
	picked := sel(at)
	t := c.Theme()
	y := func(depth int) float32 { return 1 - (float32(depth)+0.5)/float32(deepest+1) }
	bw, bh := t.Space(22), t.Space(7)
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		plot(label, mc.Axes{}, o.Height, func(area ui.Element) {
			g := grow()
			fx, fy := make([]float32, len(nodes)), make([]float32, len(nodes))
			for i, b := range nodes {
				fx[i], fy[i] = b.x/float32(leaves), y(b.depth)
			}
			ex, ey := eased("x", fx), eased("y", fy)
			area.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				for i, b := range nodes {
					if b.parent < 0 {
						continue
					}
					x0, y0 := mc.X(r, ex[b.parent]), mc.Y(r, ey[b.parent])+bh/2
					x1, y1 := mc.X(r, ex[i]), mc.Y(r, ey[i])-bh/2
					var link ui.Path
					link.MoveTo(x0, y0).CubeTo(x0, (y0+y1)/2, x1, (y0+y1)/2, x1, y1)
					p.StrokePath(link.Trim(0, g), 1.5, s.Palette.Border)
				}
			}))
			for i, b := range nodes {
				box := mc.Point(fx[i], fy[i], bw, bh).Style(s.Radius(t.Radius), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip), s.Padding(0, t.Space(1.5))).Focusable().Label(b.name).Tooltip(b.name).Key(i)
				ink := tone(t, b.top)
				hover := ui.NewSignal(false)
				box.OnHover(hover.Set)
				// The node's fill follows the choice and the pointer through a
				// binding, the way a mark's ink does.
				box.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					fill := ink.Mix(t.Background, 0.8)
					if at := picked.Get(); at >= 0 && at != i {
						fill = fill.Alpha(0.5)
					}
					if hover.Get() || picked.Get() == i {
						fill = ink.Mix(t.Background, 0.55)
					}
					return fill
				}, ui.Snappy).Get), s.BorderWidth(1), s.BorderColor(ink))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(box, s.Transform{Y: t.Space(2)}, time.Duration(b.depth)*90*time.Millisecond)
				box.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(b.name).Style(s.NoWrap(true), s.FontSize(t.Rem(0.75)))
				})
				box.OnClick(func() {
					choose(root, picked, i, "TreeDiagram")
				})
			}
		})
	})
}
