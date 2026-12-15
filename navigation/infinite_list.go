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
	// once 把「要下一页」收敛成一次请求：asked 记着上次请求时的行数，行数没变就直接返回。
	once := func(why string) {
		if loading || count == asked.Peek() {
			return
		}
		asked.Set(count)
		kit.Log("InfiniteList", "more", "count", count, "why", why)
		more()
	}
	// 当滚动接近结束时询问更多：compute 读 st.Y()/MaxY() 两支跟踪信号，所以布局一变、
	// 滚动一动就会重算。这里用 Watch 而不是 Effect，因为 once 要写 asked、还要回调宿主
	// （宿主多半就在里面置自己的 loading）：写信号得落在 apply 这一半，落在 Effect 体里
	// 会被图报成越界写（Tester.OwnedWrites）。键取这一对值而不是「近末」这个 bool，为的
	// 是跟原先的 Effect 同语义：只要滚动或布局动了就再跑一次 once，由它自己按 asked 去重。
	ui.Watch(
		func() [2]float32 { return [2]float32{st.Y(), st.MaxY()} },
		func(v, _ [2]float32) {
			if v[1] > 0 && v[1]-v[0] < t.Space(30) {
				once("end")
			}
		})
	// 装得下的列表永远不会滚动，上面那道 Watch 因此听不到它：等列布局出高度后
	// 补问一次，然后不再索要帧。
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
