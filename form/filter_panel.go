package form

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	// A check keeps its own state while the view stands; clearing the filters
	// renews the panel, so every check is made again on the empty selection.
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	return root.Children(func() {
		ui.DynamicOn(rev.Get, func(int) {
			for _, f := range facets {
				kit.Arrive(ui.Column().Key(f.Title).Style(s.Width(s.Fill), s.Gap(t.Space(2))), s.Transform{}, 0).Children(func() {
					ui.Text(f.Title).Style(s.FontWeight(600))
					for j, opt := range f.Options {
						pick := Filter{f.Title, opt}
						on := slices.Contains(*selected, pick)
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
							// The check's own copy of on lags a click, so the
							// handler asks the selection, which the click lands in
							// first, which way the box just went. The check plays
							// the Toggle cue itself, so this only counts and
							// redraws.
							choice.Check(opt, &on).Style(s.Grow(1)).OnChange(func() {
								if slices.Contains(*selected, pick) {
									*selected = slices.DeleteFunc(*selected, func(p Filter) bool { return p == pick })
								} else {
									*selected = append(*selected, pick)
								}
								bump()
								kit.Log("FilterPanel", "filters", "count", len(*selected))
							})
							kit.Muted(fmt.Sprint(f.Counts[j]))
						})
					}
				})
			}
			if len(*selected) > 0 {
				clear := kit.Arrive(button.Ghost(o.Clear), s.Transform{}, 0)
				clear.Style(ui.Animate(&ui.Transition{
					Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
					Position:  true, Size: true, Opacity: true,
				}), s.Exit(s.Opacity(0)))
				kit.Click(clear, sound.Tap, func() {
					*selected = nil
					bump()
					kit.Log("FilterPanel", "cleared")
				})
			}
		})
	})
}
