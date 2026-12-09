package navigation

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// SegmentNav 是segmented header pushing r's pages。
//
// 所选索引存在于控制驱动的信号中，因此 OnChange 读取
// sel.Peek() 的新值而不是反应式写入的主机 int
// 回来可能还没有到达。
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
