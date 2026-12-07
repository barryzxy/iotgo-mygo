package choice

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TreeItem is a labeled item with nested children.
type TreeItem struct {
	Label    string
	Children []TreeItem
}

// treeLabels lists every label of items, depth first.
func treeLabels(items []TreeItem) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.Label)
		out = append(out, treeLabels(it.Children)...)
	}
	return out
}

// TreeDropdownOptions tune a TreeDropdown; defaults read "Expand %s".
type TreeDropdownOptions struct {
	// Expand and Collapse format the branch button name.
	Expand, Collapse string
}

// TreeDropdown is a select of nested items that expand.
func TreeDropdown(label string, items []TreeItem, selected *string, o TreeDropdownOptions) ui.Element {
	c := ui.Current()
	labels := treeLabels(items)
	distinct(who("TreeDropdown", label), labels)
	if label == "" || selected == nil || !slices.Contains(labels, *selected) {
		panic("choice: " + who("TreeDropdown", label) + " needs a label and a valid selection")
	}
	if o.Expand == "" {
		o.Expand = "Expand %s"
	}
	if o.Collapse == "" {
		o.Collapse = "Collapse %s"
	}
	t := c.Theme()
	sel := ui.SelectBase(selected)
	shown := *selected
	root := trigger(sel.Trigger.Label(label), sel.Open(), 0, func() { ui.Text(shown).Style(s.SingleLine(true)) })
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	expanded := ui.Local(root, "expanded", func() map[string]bool { return map[string]bool{} })
	var level func(items []TreeItem, depth int)
	level = func(items []TreeItem, depth int) {
		for _, it := range items {
			ui.Row().Style(s.PaddingStart(t.Space(5) * float32(depth))).Transition(kit.Enter).Children(func() {
				if len(it.Children) == 0 {
					ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6)))
				} else {
					name := o.Expand
					if (*expanded)[it.Label] {
						name = o.Collapse
					}
					expand := ui.ButtonBase().Label(fmt.Sprintf(name, it.Label)).Expanded((*expanded)[it.Label]).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.Radius(t.Radius), s.TextColor(s.Palette.TextMuted))
					kit.Press(expand).Children(func() {
						chevron := ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
						// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
						// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
						chevron.Style(s.Rotate(ui.AnimateTo(func() float32 { return 90 * unit((*expanded)[it.Label]) }, ui.Snappy).Get))
					})
					kit.Click(expand, sound.Tick, func() {
						(*expanded)[it.Label] = !(*expanded)[it.Label]
						kit.Log("TreeDropdown", "expanded", "open", (*expanded)[it.Label])
					})
				}
				// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
				item := sel.Item(it.Label).Style(s.Grow(1))
				entry(item, it.Label, it.Label == *selected, item.Highlighted())
			}).Key(it.Label)
			if (*expanded)[it.Label] {
				level(it.Children, depth+1)
			}
		}
	}
	sel.Popup(func(p ui.Element) {
		panel(p)
		optionList(func() { level(items, 0) })
	})
	kit.Change(root, sound.Select, func() {
		kit.Log("TreeDropdown", "selected")
	})
	return root
}
