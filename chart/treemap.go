package chart

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// TreemapOptions tune a Treemap.
type TreemapOptions = LineOptions

// cell is one Treemap node, flattened in order.
type cell struct {
	name       string
	value      float64
	depth, top int
	kids       []int
}

// Treemap nests rectangles by value; at indexes nodes.
func Treemap(label string, roots []Node, at *int, o TreemapOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(roots) == 0 {
		panic("chart: Treemap needs a label and nodes")
	}
	var cells []cell
	var add func(ns []Node, depth, top int) []int
	add = func(ns []Node, depth, top int) []int {
		var ids []int
		for i, n := range ns {
			if depth == 0 {
				top = i
			}
			finite("Treemap", label, n.Value)
			if n.Name == "" {
				panic(fmt.Sprintf("chart: Treemap %q nodes need names", label))
			}
			id := len(cells)
			cells = append(cells, cell{name: n.Name, depth: depth, top: top})
			kids := add(n.Children, depth+1, top)
			v := n.Value
			if len(kids) > 0 {
				v = 0
				for _, k := range kids {
					v += cells[k].value
				}
			}
			if v <= 0 {
				panic(fmt.Sprintf("chart: Treemap %q leaves need values above zero", label))
			}
			cells[id].value, cells[id].kids = v, kids
			ids = append(ids, id)
		}
		return ids
	}
	tops := add(roots, 0, 0)
	chosen("Treemap", label, at, len(cells))
	picked := sel(at)
	def(&o.Format, "%g")
	t := ui.Untrack(c.Theme)
	vs := make([]float64, len(cells))
	for i, cl := range cells {
		vs[i] = cl.value
	}
	pad, head := t.Space(1), t.Rem(0.8)*1.4+t.Space(2)
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		shown := springs("v", vs)
		plot(label, mc.Axes{}, o.Height, func(area ui.Element) {
			g := growth()
			b := area.LayoutBounds()
			kit.Settle(area, []float32{b.W, b.H}, func() []float32 {
				r := area.LayoutBounds()
				return []float32{r.W, r.H}
			})
			frac := func(px, size float32) float32 {
				if size <= 0 {
					return 0
				}
				return px / size
			}
			// The insets are DIPs turned into fractions of the plot, so they can
			// only be worked out once the plot has a size. The area is not laid
			// out yet while the view runs, which is why the tiling waits until a
			// tile asks for its span: by then the grow-in has asked for frames
			// enough for the plot to be measured, and the tiles nest for real.
			var (
				boxes [][2]mc.Span
				laid  ui.Rect
			)
			layOut := func() [][2]mc.Span {
				b := area.LayoutBounds()
				if boxes != nil && b == laid {
					return boxes
				}
				boxes, laid = make([][2]mc.Span, len(cells)), b
				var lay func(ids []int, x, y mc.Span)
				lay = func(ids []int, x, y mc.Span) {
					part := make([]float64, len(ids))
					for j, id := range ids {
						part[j] = shown[id]
					}
					for j, tl := range squarify(part) {
						id := ids[j]
						bx := mc.Span{Lo: x.Lo + tl[0].Lo*(x.Hi-x.Lo), Hi: x.Lo + tl[0].Hi*(x.Hi-x.Lo)}
						by := mc.Span{Lo: y.Lo + tl[1].Lo*(y.Hi-y.Lo), Hi: y.Lo + tl[1].Hi*(y.Hi-y.Lo)}
						boxes[id] = [2]mc.Span{bx, by}
						if kids := cells[id].kids; len(kids) > 0 {
							ix := mc.Span{Lo: bx.Lo + frac(pad, b.W), Hi: bx.Hi - frac(pad, b.W)}
							iy := mc.Span{Lo: by.Lo + frac(pad, b.H), Hi: by.Hi - frac(head, b.H)}
							ix.Hi, iy.Hi = max(ix.Hi, ix.Lo), max(iy.Hi, iy.Lo)
							lay(kids, ix, iy)
						}
					}
				}
				lay(tops, mc.Span{Hi: 1}, mc.Span{Hi: 1})
				return boxes
			}
			for i, cl := range cells {
				// Tiles widen out from the plot's start edge as the chart grows; the
				// span is read each time the box is styled, so the growth is seen.
				wide := func() mc.Span {
					x := layOut()[i][0]
					rise := g.Get()
					return mc.Span{Lo: x.Lo * rise, Hi: x.Hi * rise}
				}
				narrow := func() mc.Span { return layOut()[i][1] }
				tip := fmt.Sprintf("%s: "+o.Format, cl.name, cl.value)
				ink, text := tone(t, cl.top).Mix(t.Background, 0.15*float32(cl.depth)), s.Palette.AccentText
				if len(cl.kids) > 0 {
					ink, text = tone(t, cl.top).Mix(t.Background, 0.75), s.Palette.Text
				}
				m := mark(root, picked, i, wide, narrow, ink, tip, "Treemap").Style(s.Radius(t.Radius/2), s.Padding(t.Space(1)), s.Overflow(s.Clip))
				m.Children(func() {
					ui.Text(cl.name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(text), s.NoWrap(true))
				})
			}
		})
	})
}
