package data

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Rule is a field, operator and value.
type Rule struct{ Field, Op, Value string }

// FilterBuilderOptions tune a FilterBuilder.
type FilterBuilderOptions struct {
	Add string
	// Rule part names; each takes the rule number.
	Field, Op, Value, Remove string
}

// FilterBuilder edits rules; rows enter and leave.
func FilterBuilder(label string, fields, ops []string, rs *[]Rule, o FilterBuilderOptions) ui.Element {
	c := ui.Current()
	if label == "" || rs == nil {
		panic(fmt.Sprintf("data: FilterBuilder %q needs rules", label))
	}
	rules("FilterBuilder", label, fields, ops, *rs)
	def(&o.Add, "Add filter")
	def(&o.Field, "Field %d")
	def(&o.Op, "Operator %d")
	def(&o.Value, "Value %d")
	def(&o.Remove, "Remove filter %d")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup).Label(label)
	say := ruleCopy{o.Field, o.Op, o.Value, o.Remove}
	// A row is added or removed, not edited: the rows are made again from the
	// rules as they stand, which hands each row a fresh pointer into the
	// slice. Editing a field writes through that pointer without a rebuild, so
	// the keyboard keeps its focus.
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	root.Children(func() {
		ui.DynamicOn(rev.Get, func(int) {
			for i := range *rs {
				i := i
				ui.Column().Style(s.Width(s.Fill)).Style(unfold(t.Space(2))).Key(i).Children(func() {
					ruleRow(fields, ops, &(*rs)[i], i+1, say, func() {
						kit.Log("FilterBuilder", "edited", "index", i)
					}, func() {
						*rs = slices.Delete(slices.Clone(*rs), i, i+1)
						bump()
						sound.Play(sound.Delete)
						kit.Log("FilterBuilder", "removed", "index", i)
					})
				})
			}
		})
		add := kit.Press(ui.ButtonBase().Key("add").Label(o.Add).Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius)))
		addHot := kit.
			Hover(add)

		add.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(addHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.Accent)).Children(func() {
			ui.Icon(icon.Must("plus")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(o.Add)
		})
		add.OnClick(func() {
			*rs = append(*rs, Rule{Field: fields[0], Op: ops[0]})
			bump()
			sound.Play(sound.Pop)
			kit.Log("FilterBuilder", "added", "count", len(*rs))
		})
	})
	return root
}
