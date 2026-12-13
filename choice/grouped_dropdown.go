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
	t := ui.Untrack(c.Theme)
	state := ptrString(selected)
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	sel := ui.SelectBaseOpen(state, open)
	root := trigger(sel.Trigger.Label(label), open, 0, func() { ui.Text(state).Style(s.SingleLine(true)) })
	sel.Popup(func(p ui.Element) {
		panel(p)
		optionList(func() {
			for i, g := range groups {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					head := kit.Muted(g.Title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Padding(t.Space(1.5), t.Space(2.5), t.Space(1), t.Space(2.5)))
					if i > 0 {
						head.Style(s.BorderWidth(1, 0, 0, 0)).Style(s.BorderColor(s.Palette.Border)).Style(s.Margin(t.Space(1), 0, 0, 0))
					}
					for _, option := range g.Options {
						opt := option
						item := sel.Item(option).Key(option)
						hot := wireHover(item)
						entry(item, option, func() bool { return opt == state.Get() }, hot.Get)
					}
				}).Key(g.Title)
			}
		})
	})
	kit.Change(root, sound.Select, func() {
		kit.Log("GroupedDropdown", "selected")
	})
	return root
}
