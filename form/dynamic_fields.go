package form

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DynamicField is one added field: its kind and value.
type DynamicField struct{ Kind, Value string }

// DynamicFieldsOptions tune a DynamicFields.
type DynamicFieldsOptions struct {
	// Kind labels the type select; Add and Remove label buttons.
	Kind, Add, Remove string
}

// DynamicFields adds and removes fields of chosen kinds.
func DynamicFields(fields *[]DynamicField, kinds []string, o DynamicFieldsOptions) ui.Element {
	c := ui.Current()
	if fields == nil || len(kinds) == 0 {
		panic("form: DynamicFields needs fields and kinds")
	}
	for _, f := range *fields {
		if !slices.Contains(kinds, f.Kind) {
			panic(fmt.Sprintf("form: DynamicFields kind %q is not offered", f.Kind))
		}
	}
	def(&o.Kind, "Field type")
	def(&o.Add, "Add field")
	def(&o.Remove, "Remove field")
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	ids := ui.NewSignal(&rows{})
	kind := ui.NewSignal(kinds[0])
	keys := (*ids).keys(len(*fields))
	return root.Children(func() {
		gone := -1
		for i, key := range keys {
			f := &(*fields)[i]
			ui.Row().Key(key).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Transition(rowMotion()).Children(func() {
				kit.Muted(f.Kind).Style(s.Width(t.Rem(6)))
				edited(root, ui.TextInput(&f.Value).Label(f.Kind).Style(s.Grow(1)))
				cross(o.Remove).OnClick(func() {
					gone = i
				})
			})
		}
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			choice.Dropdown(o.Kind, kinds, kind)
			plain(o.Add).OnClick(func() {
				*fields = append(*fields, DynamicField{Kind: *kind})
				(*ids).add()
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("DynamicFields", "add", "count", len(*fields))
			})
		})
		if gone >= 0 {
			*fields = append((*fields)[:gone], (*fields)[gone+1:]...)
			(*ids).drop(gone)
			root.SetChanged()
			sound.Play(sound.Delete)
			kit.Log("DynamicFields", "remove", "count", len(*fields))
		}
	})
}
