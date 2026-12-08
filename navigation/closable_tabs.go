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
func ClosableTabs(label string, names *[]string, active *int, o ClosableTabsOptions) ui.Element {
	if label == "" || names == nil || active == nil || len(*names) == 0 && *active != -1 || len(*names) > 0 && !valid(*active, len(*names)) {
		panic("navigation: ClosableTabs needs a label, tabs and an active index, -1 when empty")
	}
	def(&o.Add, "New tab")
	def(&o.Close, "Close %s")
	def(&o.Untitled, "Untitled %d")
	// 视图只跑一遍，TabBar 又是从一份静态 items 建栏：增删标签要换脸，就得给
	// ui.Dynamic 一个可比较的重建信号（切片不满足 comparable），点 add/close 时改
	// host 的 *names 再 bump 它，Dynamic 于是按新名单重画。
	rebuild := ui.NewSignal(0)
	root := ui.Column()
	root.Children(func() {
		ui.Dynamic(func() {
			_ = rebuild.Get()
			TabBar(active, tabItems(*names), TabBarOptions{
				Label: label, Look: TabLookCard, Overflow: TabOverflowNone, Closable: true, Addable: true,
				Close: o.Close, Add: o.Add,
				Closed: func(i int) {
					*names = slices.Delete(*names, i, i+1)
					if i < *active || *active >= len(*names) {
						*active--
					}
					sound.Play(sound.Close)
					kit.Log("ClosableTabs", "closed", "tabs", len(*names))
					rebuild.Set(rebuild.Peek() + 1)
				},
				Added: func() {
					*names = append(*names, fmt.Sprintf(o.Untitled, len(*names)+1))
					*active = len(*names) - 1
					sound.Play(sound.Pop)
					// 新页签就是选中项，但栏是按新下标整根重建的：引擎里的镜像信号
					// 一出生就是新值，Watch 看不见这次切换，所以这一声选择在这里补。
					sound.Play(sound.Select)
					kit.Log("ClosableTabs", "added", "tabs", len(*names))
					rebuild.Set(rebuild.Peek() + 1)
				},
				Changed: func(int) { kit.Log("ClosableTabs", "picked", "index", *active) },
			})
		})
	})
	return root
}
