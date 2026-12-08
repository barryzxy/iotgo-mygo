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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	// The rows are the caller's own fields: each add or remove renews every
	// key, so a row never points into a spot another field took.
	ids := &rows{}
	rev := ui.NewSignal(0)
	kind := kinds[0]
	return root.Children(func() {
		ui.For(func() []int {
			rev.Get()
			return ids.keys(len(*fields))
		}, func(key int) int { return key }, func(key int) {
			i := ids.at(key)
			if i < 0 || i >= len(*fields) {
				return
			}
			f := &(*fields)[i]
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Style(rowMotion()...).Children(func() {
				kit.Muted(f.Kind).Style(s.Width(t.Rem(6)), s.NoShrink(true))
				ui.TextInput(ptrString(&f.Value)).Label(f.Kind).Style(s.Grow(1))
				kit.Click(cross(o.Remove), sound.Delete, func() {
					*fields = append((*fields)[:i], (*fields)[i+1:]...)
					ids.reset()
					rev.Set(rev.Peek() + 1)
					kit.Log("DynamicFields", "remove", "count", len(*fields))
				})
			})
		})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			choice.Dropdown(o.Kind, kinds, &kind)
			kit.Click(plain(o.Add), sound.Pop, func() {
				*fields = append(*fields, DynamicField{Kind: kind})
				ids.reset()
				rev.Set(rev.Peek() + 1)
				kit.Log("DynamicFields", "add", "count", len(*fields))
			})
		})
	})
}
