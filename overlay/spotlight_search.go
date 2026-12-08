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
	t := ui.Untrack(ui.Current().Theme)
	root := ui.Box()
	openSig := hostOpen(root, open)
	st := newSearchState(openSig, nil)
	var dlg *leaving
	dlg = dialog(root, openSig, t.Space(150), dialogOpts{Label: label}, func() {
		field := ui.SearchField(st.q)
		field.Label(label).Style(s.Width(s.Fill), s.FontSize(t.Rem(1.3)))
		name := func(i int) string { return groups[flat[i][0]].Results[flat[i][1]] }
		group := func(i int) string { return groups[flat[i][0]].Title }
		pick := func(i int) {
			*chosen = flat[i]
			dlg.Choose()
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("SpotlightSearch", "chose", "group", flat[i][0], "index", flat[i][1])
		}
		// 字段只在开门时存在，键按 nil 的 live 常开。
		st.keys(field, nil, func(q string) []int { return hits(q, len(flat), name, group, nil) }, pick)
		results(st, len(flat), name, group, nil, pick, o.Empty, nil)
	})
	// 选中的那条自己报（上面），dim 与 Escape 那条由底座报。
	moved(openSig, "SpotlightSearch", nil, nil)
	return root
}
