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
	t := c.Theme()
	size, gap := t.Space(8), t.Space(1.5)
	pick := slices.Index(colors, *value)
	shown, changed := pick, false
	// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .MaxWidth(float32(o.Columns)*(size+gap) - gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.RadioGroup(func() {
		for i, col := range colors {
			name := hexOf(col)
			if o.Names != nil {
				name = o.Names[i]
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): ui.RadioBase takes a signal in 1.0, not a pointer: keep pick in a *ui.Signal and pass it
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.RadioBase(&pick, i).Label(name).Tooltip(name).Size(size, size).Style(s.Padding(t.Space(0.5)), s.Radius(t.Radius)))
			ring := s.Palette.Accent.Alpha(0)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if i == shown {
				ring = s.Palette.Accent
			} else if b.Hovered() {
				ring = s.Palette.Border
			}
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Border(2, b.AnimateColor("ring", ring, ui.Snappy)).Children(func() {
				swatch(col, size-t.Space(1)-4, size-t.Space(1)-4)
			})
			changed = kit.Changed(b, sound.Select) || changed
		}
	}).Label(label).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(gap), s.MaxWidth(float32(o.Columns)*(size+gap)-gap))
	if changed {
		*value = colors[pick]
		root.SetChanged()
		kit.Log("SwatchGrid", "picked", "index", pick)
	}
	return root
}
