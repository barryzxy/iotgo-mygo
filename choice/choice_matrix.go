package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChoiceMatrix is radio rows across shared columns; -1 unanswered.
func ChoiceMatrix(rows, columns []string, selected *[]int) ui.Element {
	c := ui.Current()
	distinct("ChoiceMatrix", rows)
	distinct("ChoiceMatrix", columns)
	if selected == nil || len(*selected) != len(rows) {
		panic("choice: ChoiceMatrix needs one answer per row")
	}
	for _, v := range *selected {
		if v < -1 || v >= len(columns) {
			panic("choice: ChoiceMatrix answer out of range")
		}
	}
	t := ui.Untrack(c.Theme)
	cell := t.Space(22)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(1)).Dividers(s.Rule{Width: 1, Color: s.Palette.Border})
	return root.Children(func() {
		ui.Row().Style(s.Padding(t.Space(2), 0)).Children(func() {
			ui.Spacer()
			for _, col := range columns {
				kit.Muted(col).Style(s.FontSize(t.Rem(0.85)), s.Width(cell), s.TextAlign(s.Center)).Key(col)
			}
		})
		for r, name := range rows {
			r, name := r, name
			// selected 是普通指针：行信号在建件那刻按它取值，改它的是下面的 handler。
			rowSel := ui.NewSignal((*selected)[r])
			ui.Row().Style(s.Padding(t.Space(1), 0)).Children(func() {
				ui.Text(name).Style(s.Grow(1))
				ui.RadioGroup(func() {
					for i, col := range columns {
						i, col := i, col
						b := ui.RadioBase(rowSel, i).Label(col).Style(s.Width(cell), s.Height(t.Space(8)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Hover(s.Background(s.Palette.SurfaceHover))).Key(col)
						b.Children(func() { dot(func() bool { return rowSel.Get() == i }) })
						b.OnChange(func() {
							(*selected)[r] = rowSel.Get()
							sound.Play(sound.Select)
							kit.Log("ChoiceMatrix", "answered", "row", r, "column", rowSel.Get())
						})
					}
				}).Label(name).Style(s.Direction(s.Horizontal))
			}).Key(name)
		}
	})
}
