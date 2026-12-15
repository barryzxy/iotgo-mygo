package navigation

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// SegmentNav 是一段压在页头上的分段开关，点它就往 r 里推对应那页。
//
// 选中位住在由控件自己驱动的信号里，所以 OnChange 用 sel.Peek() 读那个新值，
// 而不是读宿主的 int——反应式的回灌可能还没落到那里。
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
