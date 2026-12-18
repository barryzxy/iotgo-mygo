package color

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwatchGridOptions tune a SwatchGrid.
type SwatchGridOptions struct {
	// Columns per row; 8 when zero.
	Columns int
	// Names name the swatches; their hex when empty.
	Names []string
}

// SwatchGrid picks one of its colors; the chosen one rings.
func SwatchGrid(label string, colors []s.Color, value *s.Color, o SwatchGridOptions) ui.Element {
	c := ui.Current()
	if o.Columns == 0 {
		o.Columns = 8
	}
	if label == "" || len(colors) == 0 || value == nil || o.Columns < 1 || o.Names != nil && len(o.Names) != len(colors) {
		panic(fmt.Sprintf("color: SwatchGrid %q needs colors, a color, Columns >= 1 and a name per color", label))
	}
	t := ui.Untrack(c.Theme)
	size, gap := t.Space(8), t.Space(1.5)
	// 选中的下标住进信号：RadioBase 在 1.0 吃信号，环也读它画。
	sel := ui.NewSignal(slices.Index(colors, *value))
	// 只接回宿主换色，点击仍由 RadioBase 报告；列表外的颜色表示没有选中色块。
	last := *value
	kit.EveryTick(func() {
		if v := *value; v != last {
			last = v
			sel.Set(slices.Index(colors, v))
		}
	})
	var root ui.Element
	root = ui.RadioGroup(func() {
		for i, col := range colors {
			i, col := i, col
			name := hexOf(col)
			if o.Names != nil {
				name = o.Names[i]
			}
			b := kit.Press(ui.RadioBase(sel, i).Label(name).Tooltip(name).
				Style(s.Width(size), s.Height(size), s.Padding(t.Space(0.5)), s.Radius(t.Radius))).Key(i)
			hot := kit.Hover(b)
			ring := ui.AnimateColorTo(func() s.Color {
				if sel.Get() == i {
					return s.Palette.Accent
				}
				if hot.Get() {
					return s.Palette.Border
				}
				return s.Palette.Accent.Alpha(0)
			}, ui.Snappy)
			b.Style(s.BorderWidth(2), s.BorderColor(ring.Get)).Children(func() {
				swatch(col, size-t.Space(1)-4, size-t.Space(1)-4)
			})
			// 点按与方向键都走 RadioBase 的选值：OnChange 里写回调用方的颜色。
			b.OnChange(func() {
				*value = colors[sel.Peek()]
				last = *value
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("SwatchGrid", "picked", "index", sel.Peek())
			})
		}
	}).Label(label).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(gap), s.MaxWidth(float32(o.Columns)*(size+gap)-gap))
	return root
}
