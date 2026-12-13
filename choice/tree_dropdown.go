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
	t := ui.Untrack(ui.Current().Theme)
	state := ptrString(selected)
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	sel := ui.SelectBaseOpen(state, open)
	root := trigger(sel.Trigger.Label(label), open, 0, func() {
		ui.Text(state).Style(s.SingleLine(true))
	})
	expanded := map[string]bool{}
	touch := ui.NewSignal(0)
	isOpen := func(name string) bool {
		touch.Get()
		return expanded[name]
	}
	toggle := func(name string) {
		expanded[name] = !expanded[name]
		touch.Set(touch.Get() + 1)
	}
	var level func(branch []TreeItem, depth int)
	level = func(branch []TreeItem, depth int) {
		for _, it := range branch {
			item := it
			ui.Row().Style(s.PaddingStart(t.Space(5)*float32(depth)), kit.Enter).Children(func() {
				if len(item.Children) == 0 {
					ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6)))
				} else {
					lbl := item.Label
					expandName := func() string {
						touch.Get()
						if isOpen(lbl) {
							return fmt.Sprintf(o.Collapse, lbl)
						}
						return fmt.Sprintf(o.Expand, lbl)
					}
					expand := ui.ButtonBase().Label(expandName).Expanded(func() bool {
						touch.Get()
						return isOpen(lbl)
					}).Style(s.Width(t.Space(6)), s.Height(t.Space(6)), s.Radius(t.Radius), s.TextColor(s.Palette.TextMuted))
					kit.Press(expand).Children(func() {
						chevron := ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
						chevron.Style(s.Rotate(ui.AnimateTo(func() float32 { return 90 * unit(isOpen(item.Label)) }, ui.Snappy).Get))
					})
					kit.Click(expand, sound.Tick, func() {
						toggle(item.Label)
						kit.Log("TreeDropdown", "expanded", "open", isOpen(item.Label))
					})
				}
				row := sel.Item(item.Label).Style(s.Grow(1))
				rowHot := wireHover(row)
				lbl := item.Label
				entry(row, item.Label, func() bool { return lbl == state.Get() }, rowHot.Get)
			}).Key(item.Label)
			if isOpen(item.Label) {
				level(item.Children, depth+1)
			}
		}
	}
	sel.Popup(func(p ui.Element) {
		panel(p)
		optionList(func() {
			ui.Dynamic(func() {
				touch.Get()
				level(items, 0)
			})
		})
	})
	kit.Change(root, sound.Select, func() {
		kit.Log("TreeDropdown", "selected")
	})
	return root
}
