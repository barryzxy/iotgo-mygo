package chart

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaffleOptions 用于配置 Waffle。
type WaffleOptions = PieOptions

// Waffle 按占比填满 10×10 格。
func Waffle(label string, names []string, vs []float64, at *int, o WaffleOptions) ui.Element {
	c := ui.Current()
	values("Waffle", label, names, vs)
	sum := 0.0
	for _, v := range vs {
		if v < 0 {
			panic(fmt.Sprintf("chart: Waffle %q values must not be negative", label))
		}
		sum += v
	}
	if sum == 0 {
		panic(fmt.Sprintf("chart: Waffle %q needs a value above zero", label))
	}
	chosen("Waffle", label, at, len(names))
	picked := sel(at)
	def(&o.Format, "%g")
	t := ui.Untrack(c.Theme)
	size := side("Waffle", label, o.Size, t.Space(56))
	gap := t.Space(0.75)
	cell := (size - 9*gap) / 10
	want := shares(vs, 100)
	root := ui.Column().Style(s.Gap(t.Space(3)), s.Align(s.Center))
	return root.Children(func() {
		var owner []int
		for i, k := range shares(springs("v", vs), 100) {
			for range k {
				owner = append(owner, i)
			}
		}
		filled := func(k int, g float32) bool { return float32(k) < g*100 }
		wheel{label: label, comp: "Waffle", n: len(names), size: size,
			hit: func(x, y, g float32) int {
				col, row := int((x+size/2)/(cell+gap)), int((y+size/2)/(cell+gap))
				if x+size/2 < 0 || y+size/2 < 0 || col > 9 || row > 9 || !filled(row*10+col, g) {
					return -1
				}
				return owner[row*10+col]
			},
			describe: func(i int) string {
				return fmt.Sprintf("%s: "+o.Format+" (%d%%)", names[i], vs[i], want[i])
			},
			draw: func(p *ui.Painter, r ui.Rect, hot int, g float32) {
				for k, i := range owner {
					box := ui.Rect{X: r.X + float32(k%10)*(cell+gap), Y: r.Y + float32(k/10)*(cell+gap), W: cell, H: cell}
					// 空格子的灰也从主题读：命中那一格要把它混向文本色，而
					// Color.Mix 把 s.Palette 符号色当黑色混合（year_heat.go 同形）。
					ink := t.Border.Alpha(0.5)
					if filled(k, g) {
						ink = tone(t, i)
						if picked.Get() >= 0 && picked.Get() != i {
							ink = ink.Alpha(0.35)
						}
						if i == hot {
							ink = ink.Mix(t.Text, 0.15)
						}
					}
					p.Fill(box, ink, cell/4)
				}
			},
		}.build(root, picked, nil)
		legend(names)
	})
}
