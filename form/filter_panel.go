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
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	return root.Children(func() {
		for _, f := range facets {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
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
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			clear := button.Ghost(o.Clear).Transition(ui.ElementTransition{Exit: &ui.Motion{}})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			// TODO(mygo 1.0): this handler changes *selected, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			kit.Arrive(clear, s.Transform{}, 0).OnClick(func() {
				*selected = nil
				root.SetChanged()
				kit.Log("FilterPanel", "cleared")
			})
		}
	})
}
