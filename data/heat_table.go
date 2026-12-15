package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeatTableOptions 用于配置 HeatTable。
type HeatTableOptions struct {
	// Format 打印数值；空则用 "%g"。
	Format string
}

// HeatTable tints cells by value; a tint is fixed at assembly.
// Values come by value, so a cell cannot follow a later change.
func HeatTable(label string, rows, cols []string, values [][]float64, o HeatTableOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(rows) == 0 || len(cols) == 0 || len(values) != len(rows) {
		panic(fmt.Sprintf("data: HeatTable %q needs rows, columns and a value row each", label))
	}
	unique("HeatTable", label, rows)
	unique("HeatTable", label, cols)
	lo, hi := values[0][0], values[0][0]
	for _, vs := range values {
		if len(vs) != len(cols) {
			panic(fmt.Sprintf("data: HeatTable %q rows need a value per column", label))
		}
		for _, v := range vs {
			if !finite64(v) {
				panic(fmt.Sprintf("data: HeatTable %q values must be finite", label))
			}
			lo, hi = min(lo, v), max(hi, v)
		}
	}
	def(&o.Format, "%g")
	t := ui.Untrack(c.Theme)
	w := t.Space(28)
	root := frame(label)
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Background(s.Palette.Surface), s.Padding(theme.InsetRow.Pad())).Children(func() {
			ui.Box().Style(s.Width(w), s.NoShrink(true))
			for i, col := range cols {
				kit.Muted(col).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)), s.Grow(1), s.Basis(0), s.TextAlign(s.Center), s.SingleLine(true)).Key(i)
			}
		})
		for r, name := range rows {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(0.5), t.Space(3)), s.Align(s.Center)).Children(func() {
				ui.Text(name).Style(s.Width(w), s.NoShrink(true), s.SingleLine(true))
				for i, v := range values[r] {
					k := float32(0.5)
					if hi > lo {
						k = float32((v - lo) / (hi - lo))
					}
					cell := ui.Box().Style(s.Grow(1), s.Basis(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(t.Space(2), t.Space(1)), s.Radius(t.Radius/2)).Key(i)
					// 数值是按值递进来的，这一格的浓度装配完就定下来了：
					// 再套一层补间只是每帧重造同一个终值，直接给定值就好。
					cell.Style(s.Background(s.Palette.Accent.Alpha(0.06 + 0.7*k))).Style(s.TextColor(t.Text.Mix(t.AccentText, unit(k > 0.5)))).
						Label(fmt.Sprintf("%s, %s", name, cols[i])).Children(func() {
						kit.Numeric(fmt.Sprintf(o.Format, v))
					})
				}
			}).Key(name)
		}
	})
}
