package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ResultGroup is a titled group of search results.
type ResultGroup struct {
	Title   string
	Results []string
}

// SpotlightSearchOptions tune a SpotlightSearch.
type SpotlightSearchOptions struct {
	// Empty shows when nothing matches.
	Empty string
}

// SpotlightSearch is a large centered search with grouped results.
func SpotlightSearch(label string, groups []ResultGroup, chosen *[2]int, open *bool, o SpotlightSearchOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(groups) == 0 || chosen == nil || open == nil {
		panic(fmt.Sprintf("overlay: SpotlightSearch %q needs groups, a choice and open", label))
	}
	var flat [][2]int
	for g, grp := range groups {
		if grp.Title == "" {
			panic(fmt.Sprintf("overlay: SpotlightSearch %q groups need titles", label))
		}
		for i := range grp.Results {
			flat = append(flat, [2]int{g, i})
		}
	}
	def(&o.Empty, "No results")
	t := c.Theme()
	root := ui.Box()
	query := searchText(root, *open)
	// TODO(mygo 1.0): Dismissed() is gone: overlays close by their open signal
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if dialog(open, t.Space(150), label, nil, func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		field := ui.SearchField(query).Label(label).Style(s.Width(s.Fill), s.FontSize(t.Rem(1.3)))
		results(root, field, *query, len(flat), func(i int) string { return groups[flat[i][0]].Results[flat[i][1]] },
			func(i int) string { return groups[flat[i][0]].Title }, nil, func(i int) {
				*chosen, *open = flat[i], false
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("SpotlightSearch", "chose", "group", flat[i][0], "index", flat[i][1])
			}, o.Empty, nil)
	}).Dismissed() {
		root.SetChanged()
	}
	moved(root, *open, "SpotlightSearch")
	return root
}
