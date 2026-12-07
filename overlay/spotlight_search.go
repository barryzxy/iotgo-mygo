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
	Empty string
}

// SpotlightSearch is a large centered search with grouped results.
func SpotlightSearch(label string, groups []ResultGroup, chosen *[2]int, open *bool, o SpotlightSearchOptions) ui.Element {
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
	t := ui.Current().Theme()
	root := ui.Box()
	openSig := hostOpen(root, open)
	st := newSearchState(openSig, nil)
	openSigDialog := dialog(root, open, t.Space(150), label, nil, func() {
		field := ui.SearchField(st.q)
		field.Label(label).Style(s.Width(s.Fill), s.FontSize(t.Rem(1.3)))
		results(root, field, st, len(flat), func(i int) string { return groups[flat[i][0]].Results[flat[i][1]] },
			func(i int) string { return groups[flat[i][0]].Title }, nil, func(i int) {
				*chosen = flat[i]
				openSig.Set(false)
				sound.Play(sound.Select)
				kit.Log("SpotlightSearch", "chose", "group", flat[i][0], "index", flat[i][1])
			}, o.Empty, nil)
	})
	onClosed(openSigDialog, func() { root.SetChanged() })
	moved(openSig, "SpotlightSearch", nil, nil)
	return root
}
