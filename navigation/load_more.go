package navigation

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoadMoreOptions 调整 LoadMore。
type LoadMoreOptions struct {
	// Step 是shown per click；10 when zero。
	Step int
	// More 是the button's copy。
	More string
}

// LoadMore 显示项目和更多按钮。
func LoadMore(label string, shown *int, total int, item func(i int), o LoadMoreOptions) ui.Element {
	c := ui.Current()
	if o.Step == 0 {
		o.Step = 10
	}
	if label == "" || shown == nil || item == nil || total < 0 || *shown < 0 || *shown > total || o.Step < 1 {
		panic(fmt.Sprintf("navigation: LoadMore %q needs 0 <= shown <= total, an item builder and Step >= 1", label))
	}
	def(&o.More, "Show more")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Label(label)
	sel := ptrInt(shown)
	start := ui.NewSignal(0)
	return root.Children(func() {
		// 显示多少项目取决于显示的信号，因此列表和
		// “更多”按钮移动时会重新绘制； start 标记第一项
		// 最新一批，所以他们的到达从那里开始。
		ui.Dynamic(func() {
			for i := range sel.Get() {
				kit.Arrive(ui.Column().Style(s.Width(s.Fill)), s.Transform{Y: 6}, time.Duration(min(max(i-start.Get(), 0), 10))*40*time.Millisecond).
					Children(func() { item(i) }).Key(i)
			}
			if sel.Get() < total {
				kit.Click(button.Outline(o.More).Style(s.AlignSelf(s.Center)).Style(kit.Enter), sound.Tap, func() {
					start.Set(sel.Peek())
					sel.Set(min(total, sel.Peek()+o.Step))
					kit.Log("LoadMore", "more", "shown", sel.Peek())
				}).Key("more")
			}
		})
	})
}
