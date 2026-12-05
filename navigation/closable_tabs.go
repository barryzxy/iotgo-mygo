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
	items := tabItems(*names)
	closed, added, picked := -1, false, false
	root, panel := TabBar(c, active, items, TabBarOptions{
		Look: TabLookCard, Overflow: TabOverflowNone, Closable: true, Addable: true,
		Close: o.Close, Add: o.Add,
		// 回调只报事件，切片的增删留到这一轮画完再做。
		Closed: func(i int) { closed = i }, Added: func() { added = true },
		Changed: func(int) { picked = true },
	})
	panel.Label(label)
	switch {
	case closed >= 0:
		*names = slices.Delete(*names, closed, closed+1)
		if closed < *active || *active >= len(*names) {
			*active--
		}
		root.SetChanged()
		sound.Play(sound.Close)
		kit.Log("ClosableTabs", "closed", "tabs", len(*names))
	case added:
		*names = append(*names, fmt.Sprintf(o.Untitled, len(*names)+1))
		*active = len(*names) - 1
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("ClosableTabs", "added", "tabs", len(*names))
	case picked:
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("ClosableTabs", "picked", "index", *active)
	}
	return root
}
