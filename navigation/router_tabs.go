package navigation

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RouterTabs 是 r 页面上的选项卡，可以滑动。
func RouterTabs(label string, r *ui.Router, pages []Page, page func(rt *ui.Route)) ui.Element {
	c := ui.Current()
	// 起手这一页只是种子：真正跟着路由走的是下面那条 Watch（它调 routed 读 r.Path）。
	at := ui.Untrack(func() int { return routed("RouterTabs", label, r, pages) })
	if page == nil {
		panic(fmt.Sprintf("navigation: RouterTabs %q needs a page builder", label))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	// 显示的索引位于信号中，因此 TabsBase 驱动它并将其读回。
	// 最后的存在只是为了决定滑动方向； Slide 是关键帧值
	// 身体跟随 LivePose，每当路线移动时都会重播。
	sel := ui.NewSignal(at)
	last := ui.NewSignal(at)
	slide := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 0}, {At: time.Millisecond, Value: 0}})
	// r.Path() 读取路由器的信号，因此该监视在每个路由器上重新运行
	// 导航——无论是从这里开始还是从其他地方开始——这就是使
	// 下划线和幻灯片遵循运行一次的视图中的路线。
	ui.Watch(func() int { return routed("RouterTabs", label, r, pages) }, func(now, _ int) {
		if now < 0 || now == last.Peek() {
			return
		}
		d := float32(1)
		if (now < last.Peek()) != (c.Direction() == ui.RightToLeft) {
			d = -1
		}
		sel.Set(now)
		last.Set(now)
		space := t.Space(8)
		slide.Play([]ui.Keyframe{{At: 0, Value: 0}, {At: time.Millisecond, Value: d * space},
			{At: 250 * time.Millisecond, Value: 0, Ease: ui.EaseOut}}, ui.KeyframeOptions{})
	})
	return root.Children(func() {
		parts := ui.TabsBase(sel)
		list := parts.List.Label(label).Style(s.Gap(t.Space(1)))
		id := list.ID()
		list.Children(func() {
			// 当索引移动时重建下划线标记：下划线读取a
			// 标志上是普通的，所以整行都跟随 sel 到 Dynamic。
			ui.Dynamic(func() {
				cur := sel.Get()
				for i, p := range pages {
					underlined(parts.Tab(), p.Name, i == cur, id, nil).Key(i)
				}
			})
		})
		kit.Change(list, sound.Select, func() {
			i := sel.Peek()
			r.Push(pages[i].Path)
			kit.Log("RouterTabs", "pushed", "index", i)
		})
		ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
			body := ui.Column().Style(s.Width(s.Fill))
			body.Style(ui.LivePose(ui.AnimatedPose{X: slide})).Children(func() { r.View(page) })
		})
	})
}
