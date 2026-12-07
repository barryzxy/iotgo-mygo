package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DropdownGroup is a titled section of options.
type DropdownGroup struct {
	Title   string
	Options []string
}

// GroupedDropdown is a select whose options sit under section titles.
func GroupedDropdown(label string, groups []DropdownGroup, selected *string) ui.Element {
	c := ui.Current()
	var all, titles []string
	for _, g := range groups {
		if len(g.Options) == 0 {
			panic("choice: " + who("GroupedDropdown", label) + " groups need options")
		}
		titles, all = append(titles, g.Title), append(all, g.Options...)
	}
	distinct(who("GroupedDropdown", label), titles)
	distinct(who("GroupedDropdown", label), all)
	if label == "" || selected == nil || !slices.Contains(all, *selected) {
		panic("choice: " + who("GroupedDropdown", label) + " needs a label and a valid selection")
	}
	t := c.Theme()
	sel := ui.SelectBase(selected)
	shown := *selected
	root := trigger(sel.Trigger.Label(label), sel.Open(), 0, func() { ui.Text(shown).Style(s.SingleLine(true)) })
	sel.Popup(func(p ui.Element) {
		panel(p)
		optionList(func() {
			for i, g := range groups {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(g.Title)
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					head := kit.Muted(g.Title).FontSize(t.Rem(0.8)).Bold().Padding(t.Space(1.5), t.Space(2.5), t.Space(1), t.Space(2.5))
					if i > 0 {
						head.BorderWidth(1, 0, 0, 0).BorderColor(s.Palette.Border).Margin(t.Space(1), 0, 0, 0)
					}
					for _, option := range g.Options {
						c.Key(option)
						item := sel.Item(option)
						entry(item, option, option == *selected, item.Highlighted())
					}
				})
			}
		})
	})
	if kit.Changed(root, sound.Select) {
		kit.Log("GroupedDropdown", "selected")
	}
	return root
}
