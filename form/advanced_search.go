package form

import (
	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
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
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	// A rule is a row the caller owns: adding or removing one gives every row
	// a new key, so the rows are made again against the moved slice, and no
	// row keeps a pointer into a spot another rule took.
	ids := &rows{}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	root.Children(func() {
		ui.For(func() []int {
			rev.Get()
			return ids.keys(len(*rules))
		}, func(key int) int { return key }, func(key int) {
			i := ids.at(key)
			if i < 0 || i >= len(*rules) {
				return
			}
			r := &(*rules)[i]
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Style(rowMotion()...).Children(func() {
				choice.Dropdown(o.FieldLabel, fields, &r.Field)
				choice.Dropdown(o.OpLabel, o.Operators, &r.Op)
				ui.TextInput(ptrString(&r.Value)).Label(o.ValueLabel).Style(s.Grow(1))
				kit.Click(button.IconButton(o.Remove, "x", button.IconButtonOptions{}), sound.Tap, func() {
					*rules = append((*rules)[:i], (*rules)[i+1:]...)
					ids.reset()
					bump()
					kit.Log("AdvancedSearch", "remove", "rules", len(*rules))
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
			kit.Click(button.Ghost(o.Add), sound.Tap, func() {
				*rules = append(*rules, Rule{Field: fields[0], Op: o.Operators[0]})
				ids.reset()
				bump()
				kit.Log("AdvancedSearch", "add", "rules", len(*rules))
			})
			ui.Box().Style(s.Grow(1))
			search = button.Solid(o.Search).Disabled(func() bool {
				rev.Get()
				return len(*rules) == 0
			})
		})
	})
	return root, search
}
