package form

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Facet is titled options with their result counts.
type Facet struct {
	Title   string
	Options []string
	Counts  []int
}

// Filter is one chosen option of a facet.
type Filter struct{ Facet, Option string }

// FilterPanelOptions tune a FilterPanel.
type FilterPanelOptions struct {
	// Clear is the clear button's copy.
	Clear string
}

// FilterPanel checks facet options with counts and clears them.
func FilterPanel(facets []Facet, selected *[]Filter, o FilterPanelOptions) ui.Element {
	c := ui.Current()
	if len(facets) == 0 || selected == nil {
		panic("form: FilterPanel needs facets and a selection")
	}
	for _, f := range facets {
		if f.Title == "" || len(f.Options) == 0 || len(f.Counts) != len(f.Options) {
			panic(fmt.Sprintf("form: FilterPanel facet %q needs options with counts", f.Title))
		}
	}
	def(&o.Clear, "Clear filters")
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	return root.Children(func() {
		for _, f := range facets {
			kit.Arrive(ui.Column().Key(f.Title).Style(s.Width(s.Fill), s.Gap(t.Space(2))), s.Transform{}, 0).Children(func() {
				ui.Text(f.Title).Style(s.FontWeight(600))
				for j, opt := range f.Options {
					pick := Filter{f.Title, opt}
					on := slices.Contains(*selected, pick)
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						choice.Check(opt, &on).Grow(1).OnChange(func() {
							if on {
								*selected = append(*selected, pick)
							} else {
								*selected = slices.DeleteFunc(*selected, func(p Filter) bool { return p == pick })
							}
							root.SetChanged()
							kit.Log("FilterPanel", "filters", "count", len(*selected))
						})
						kit.Muted(fmt.Sprint(f.Counts[j]))
					})
				}
			})
		}
		if len(*selected) > 0 {
			clear := button.Ghost(o.Clear).Transition(ui.ElementTransition{Exit: &ui.Motion{}})
			kit.Arrive(clear, s.Transform{}, 0).OnClick(func() {
				*selected = nil
				root.SetChanged()
				kit.Log("FilterPanel", "cleared")
			})
		}
	})
}
