package form

import (
	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Rule is one AdvancedSearch condition.
type Rule struct{ Field, Op, Value string }

// AdvancedSearchOptions tune an AdvancedSearch.
type AdvancedSearchOptions struct {
	// Operators default to contains, is, is not and starts with.
	Operators []string
	// The rest are labels and button copy.
	FieldLabel, OpLabel, ValueLabel, Remove, Add, Search string
}

// AdvancedSearch edits field, operator and value rules.
func AdvancedSearch(fields []string, rules *[]Rule, o AdvancedSearchOptions) (root, search ui.Element) {
	c := ui.Current()
	if len(fields) == 0 || rules == nil {
		panic("form: AdvancedSearch needs fields and rules")
	}
	if len(o.Operators) == 0 {
		o.Operators = []string{"contains", "is", "is not", "starts with"}
	}
	def(&o.FieldLabel, "Field")
	def(&o.OpLabel, "Operator")
	def(&o.ValueLabel, "Value")
	def(&o.Remove, "Remove rule")
	def(&o.Add, "Add rule")
	def(&o.Search, "Search")
	t := c.Theme()
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	ids := ui.NewSignal(&rows{})
	keys := (*ids).keys(len(*rules))
	root.Children(func() {
		gone := -1
		for i, key := range keys {
			r := &(*rules)[i]
			ui.Row().Key(key).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Transition(rowMotion()).Children(func() {
				edited(root, choice.Dropdown(o.FieldLabel, fields, &r.Field))
				edited(root, choice.Dropdown(o.OpLabel, o.Operators, &r.Op))
				edited(root, ui.TextInput(&r.Value).Label(o.ValueLabel).Style(s.Grow(1)))
				button.IconButton(o.Remove, "x", button.IconButtonOptions{}).OnClick(func() {
					gone = i
				})
			})
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
			button.Ghost(o.Add).OnClick(func() {
				*rules = append(*rules, Rule{Field: fields[0], Op: o.Operators[0]})
				(*ids).add()
				root.SetChanged()
				kit.Log("AdvancedSearch", "add", "rules", len(*rules))
			})
			ui.Box().Style(s.Grow(1))
			search = button.Solid(o.Search).Disabled(len(*rules) == 0)
		})
		if gone >= 0 {
			*rules = append((*rules)[:gone], (*rules)[gone+1:]...)
			(*ids).drop(gone)
			root.SetChanged()
			kit.Log("AdvancedSearch", "remove", "rules", len(*rules))
		}
	})
	return root, search
}
