package data

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	ids := ui.Local(root, "ids", func() []int { return nil })
	next := ui.Local(root, "next", func() int { return 0 })
	if len(*ids) != len(*rs) {
		*ids = nil
		for range *rs {
			*ids = append(*ids, *next)
			*next++
		}
	}
	say := ruleCopy{o.Field, o.Op, o.Value, o.Remove}
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	moves := ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Y: -t.Space(2)}, Exit: &ui.Motion{Collapse: true}}
	root.Children(func() {
		drop := -1
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i := range *rs {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key((*ids)[i])
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			ui.Column().Style(s.Width(s.Fill)).Transition(moves).Children(func() {
				edited, remove := ruleRow(fields, ops, &(*rs)[i], i+1, say)
				if edited {
					root.SetChanged()
					kit.Log("FilterBuilder", "edited", "index", i)
				}
				if remove {
					drop = i
				}
			})
		}
		if drop >= 0 {
			*rs, *ids = slices.Delete(slices.Clone(*rs), drop, drop+1), slices.Delete(slices.Clone(*ids), drop, drop+1)
			root.SetChanged()
			sound.Play(sound.Delete)
			kit.Log("FilterBuilder", "removed", "index", drop)
		}
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		add := kit.Press(ui.ButtonBase().Key("add").Label(o.Add).Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius)))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		add.Background(add.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(add.Hovered())), ui.Snappy)).TextColor(s.Palette.Accent).Children(func() {
			ui.Icon(icon.Must("plus")).Size(theme.IconSizePx, theme.IconSizePx)
			ui.Text(o.Add)
		})
		// TODO(mygo 1.0): this handler changes *rs, *ids, *next, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		add.OnClick(func() {
			*rs = append(*rs, Rule{Field: fields[0], Op: ops[0]})
			*ids = append(*ids, *next)
			*next++
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("FilterBuilder", "added", "count", len(*rs))
		})
	})
	return root
}
