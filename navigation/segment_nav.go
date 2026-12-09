package navigation

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// SegmentNav is a segmented header pushing r's pages.
//
// The chosen index lives in a signal the control drives, so OnChange reads the
// fresh value with sel.Peek() rather than a host int that the reactive write
// back may not have reached yet.
func SegmentNav(label string, r *ui.Router, pages []Page) ui.Element {
	// 起手那一格是快照：之后 sel 由控件自己推，路由变化不再回灌。
	sel := ui.NewSignal(ui.Untrack(func() int { return routed("SegmentNav", label, r, pages) }))
	names := make([]string, len(pages))
	for i, p := range pages {
		names[i] = p.Name
	}
	root := ui.Segmented(sel, names...).Label(label)
	kit.Change(root, sound.Select, func() {
		i := sel.Peek()
		r.Push(pages[i].Path)
		kit.Log("SegmentNav", "pushed", "index", i)
	})
	return root
}
