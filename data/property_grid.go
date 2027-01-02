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
	t := ui.Untrack(c.Theme)
	root := frame(label)
	root.Children(func() {
		for i, p := range props {
			row := hovered(nil).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad())).Key(i)
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, time.Duration(i)*30*time.Millisecond).Children(func() {
				kit.Muted(p.Name).Style(s.Width(t.Space(36)), s.NoShrink(true), s.SingleLine(true))
				// The editor writes a signal in 1.0, so the property it stands
				// for is bridged both ways: the edit lands in the host's pointer
				// and a value the app sets reaches the input.
				var e ui.Element
				// ui.NumberInput 从 1.0.0-beta.16 起回 *NumberInputElement（#4357，为的是
				// 让宿主能给 Input/Decrement/Increment 三个子件打扮），而 ui.Element 是结构体，
				// 所以落到这个变量上时要取内嵌的那一份。
				switch v := p.Value.(type) {
				case *string:
					e = ui.TextInput(host(v)).Label(p.Name).Style(s.Grow(1))
				case *bool:
					e = ui.Switch(host(v), p.Name)
				case *float64:
					step := p.Step
					if step == 0 {
						step = 1
					}
					e = ui.NumberInput(host(v), p.Min, p.Max, step).Label(p.Name).Style(s.Grow(1)).Element
				default:
					panic(fmt.Sprintf("data: PropertyGrid %q cannot edit %T", label, p.Value))
				}
				e.OnChange(func() {
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("PropertyGrid", "edited", "index", i)
				})
			})
		}
	})
	return root
}
