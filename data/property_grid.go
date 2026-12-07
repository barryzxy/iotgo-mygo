package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Property is a named *string, *bool or *float64.
type Property struct {
	Name  string
	Value any
	// Min, Max and Step bound a number.
	Min, Max, Step float64
}

// PropertyGrid edits typed properties, one row each.
func PropertyGrid(label string, props []Property) ui.Element {
	c := ui.Current()
	if label == "" || len(props) == 0 {
		panic(fmt.Sprintf("data: PropertyGrid %q needs properties", label))
	}
	var names []string
	for _, p := range props {
		names = append(names, p.Name)
		if v, ok := p.Value.(*float64); ok {
			bad := !finite64(p.Min) || !finite64(p.Max) || !finite64(p.Step) || !finite64(*v) || p.Max <= p.Min || p.Step < 0
			if bad || *v < p.Min || *v > p.Max {
				panic(fmt.Sprintf("data: PropertyGrid %q number %q needs finite Min < Max, Step and value", label, p.Name))
			}
		}
	}
	unique("PropertyGrid", label, names)
	t := c.Theme()
	root := frame(label)
	root.Children(func() {
		for i, p := range props {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := hovered(false).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, time.Duration(i)*30*time.Millisecond).Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(p.Name).Style(s.Width(t.Space(36)), s.NoShrink(true), s.SingleLine(true))
				var e ui.Element
				switch v := p.Value.(type) {
				case *string:
					e = ui.TextInput(v).Label(p.Name).Style(s.Grow(1))
				case *bool:
					// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
					e = ui.Switch(v).Label(p.Name)
				case *float64:
					step := p.Step
					if step == 0 {
						step = 1
					}
					e = ui.NumberInput(v, p.Min, p.Max, step).Label(p.Name).Style(s.Grow(1))
				default:
					panic(fmt.Sprintf("data: PropertyGrid %q cannot edit %T", label, p.Value))
				}
				if e.Changed() {
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("PropertyGrid", "edited", "index", i)
				}
			})
		}
	})
	return root
}
