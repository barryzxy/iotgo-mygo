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
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	ids := ui.Local(root, "rows", func() *rows { return &rows{} })
	kind := ui.Local(root, "kind", func() string { return kinds[0] })
	keys := (*ids).keys(len(*fields))
	return root.Children(func() {
		gone := -1
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, key := range keys {
			f := &(*fields)[i]
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			ui.Row().Key(key).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Transition(rowMotion()).Children(func() {
				// TODO(mygo 1.0): .Width(t.Rem(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(f.Kind).Style(s.Width(t.Rem(6)))
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep f.Value in a *ui.Signal and pass it
				edited(root, ui.TextInput(&f.Value).Label(f.Kind).Style(s.Grow(1)))
				// TODO(mygo 1.0): this handler changes gone, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				cross(o.Remove).OnClick(func() {
					gone = i
				})
			})
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			choice.Dropdown(o.Kind, kinds, kind)
			// TODO(mygo 1.0): this handler changes *fields, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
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
