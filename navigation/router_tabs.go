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
	// r.Path() 读的是路由器的信号，所以这支 watch 在每一次路由导航时都会重跑——
	// 不管导航是从这里发起的还是别处发起的——正是它让下划线与滑动在只跑一趟的
	// 视图里也能跟住路由。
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
			// 索引一动就重建下划线标记：underlined 读的是一个普通的 on 标志，
			// 所以整行都是经 Dynamic 跟着 sel 走的。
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
