package navigation

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// ClosableTabsOptions tune ClosableTabs.
type ClosableTabsOptions struct {
	// Add names the add button; Close and Untitled format names.
	Add, Close, Untitled string
}

// ClosableTabs are card tabs that close and add.
func ClosableTabs(c *ui.Context, label string, names *[]string, active *int, o ClosableTabsOptions) ui.Element {
	if label == "" || names == nil || active == nil || len(*names) == 0 && *active != -1 || len(*names) > 0 && !valid(*active, len(*names)) {
		panic("navigation: ClosableTabs needs a label, tabs and an active index, -1 when empty")
	}
	def(&o.Add, "New tab")
	def(&o.Close, "Close %s")
	def(&o.Untitled, "Untitled %d")
	items := make([]tabItem, len(*names))
	for i, name := range *names {
		items[i] = tabItem{Label: name}
	}
	res := drawTabs(c, active, items, tabsConfig{
		look:     lookCard,
		axis:     axisTop,
		flow:     flowNone,
		closable: true,
		addable:  true,
		words:    tabWords{Close: o.Close, Add: o.Add},
	})
	res.list.Label(label)
	switch {
	case res.closed >= 0:
		*names = slices.Delete(*names, res.closed, res.closed+1)
		if res.closed < *active || *active >= len(*names) {
			*active--
		}
		res.root.SetChanged()
		sound.Play(sound.Close)
		kit.Log("ClosableTabs", "closed", "tabs", len(*names))
	case res.added:
		*names = append(*names, fmt.Sprintf(o.Untitled, len(*names)+1))
		*active = len(*names) - 1
		res.root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("ClosableTabs", "added", "tabs", len(*names))
	case res.changed:
		res.root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("ClosableTabs", "picked", "index", *active)
	}
	return res.root
}
