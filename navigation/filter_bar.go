package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilterBarOptions tune a FilterBar.
type FilterBarOptions struct {
	// Clear names the clear-all button.
	Clear string
}

// FilterBar is filter chips with a clear-all.
func FilterBar(label string, options []string, selected *[]string, o FilterBarOptions) ui.Element {
	c := ui.Current()
	if selected == nil {
		panic(fmt.Sprintf("navigation: FilterBar %q needs a selection", label))
	}
	def(&o.Clear, "Clear all")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
	// FilterChips keeps its own chip signals and reports through OnChange, so
	// the clear button follows a flag set there: the view runs once, and a
	// bare len of *selected would be the count at build time for good.
	any := ui.NewSignal(len(*selected) > 0)
	return root.Children(func() {
		choice.FilterChips(label, options, selected).OnChange(func() {
			any.Set(len(*selected) > 0)
			root.SetChanged()
			kit.Log("FilterBar", "filtered", "count", len(*selected))
		})
		ui.Show(any.Get, func() {
			ui.Box().Style(s.NoShrink(true)).Style(kit.Enter).Children(func() {
				kit.Click(button.Ghost(o.Clear), sound.Tap, func() {
					*selected = nil
					any.Set(false)
					root.SetChanged()
					kit.Log("FilterBar", "cleared")
				})
			}).Key("clear")
		})
	})
}
