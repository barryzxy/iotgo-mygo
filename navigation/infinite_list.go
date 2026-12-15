package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InfiniteListOptions 调整 InfiniteList。
type InfiniteListOptions struct {
	// Loading 是加载行文案。
	Loading string
}

// InfiniteList 在接近末尾时请求更多。
func InfiniteList(label string, count int, loading bool, item func(i int), more func(), o InfiniteListOptions) ui.Element {
	c := ui.Current()
	if label == "" || count < 0 || item == nil || more == nil {
		panic(fmt.Sprintf("navigation: InfiniteList %q needs a count, an item builder and more", label))
	}
	def(&o.Loading, "Loading")
	t := ui.Untrack(c.Theme)
	root := ui.ScrollView().Label(label)
	st := ui.NewScrollState()
	// asked 记着已经触发 more() 的次数，贴近末尾的滚动
	// 只请求一次；滚动状态是下方 effect 读的那支信号。
	asked := ui.NewSignal[int](-1)
	root.TrackScroll(st)
	var body ui.Element
	root.Children(func() {
		body = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)))
		body.Children(func() {
			for i := range count {
				ui.Column().Style(s.Width(s.Fill)).Style(kit.Enter).Children(func() { item(i) }).Key(i)
			}
			if loading {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2)), s.Align(s.Center)).Style(kit.Enter).Children(func() {
					feedback.Spinner(o.Loading, feedback.SpinnerOptions{})
					kit.Muted(o.Loading)
				}).Key("loading")
			}
		})
	})
	// 一旦请求下一页，每次调用一次：同时具有滚动效果
	// 下面是配合检查，因此需要一次计数
	// 不管怎么说。
	once := func(why string) {
		if loading || count == asked.Peek() {
			return
		}
		asked.Set(count)
		kit.Log("InfiniteList", "more", "count", count, "why", why)
		more()
	}
	// 当滚动接近结束时询问更多：读取 st.Y()/MaxY() 跟踪
	// 滚动信号，因此效果会在视图布局和滚动时重新运行。 1.0
	// 列出了重建添加的内容，因此旧的重绘循环上没有任何等待。
	ui.Effect(func() {
		at, max := st.Y(), st.MaxY()
		if max > 0 && max-at < t.Space(30) {
			once("end")
		}
	})
	// 适合窗口的行永远不会滚动，因此效果听不到它们：
	// 列布置好后询问一个框架，然后停止询问。
	ui.OnFrame(func(ui.Frame) bool {
		if body.LayoutBounds().H == 0 {
			return true
		}
		if st.MaxY() == 0 {
			once("fits")
		}
		return false
	})
	return root
}
