package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SkipLink 在拿到焦点时展开，并把焦点移到目标上。
//
// 1.0 里聚焦目标是一个 *ui.Element，调用方经 .Ref 留着它；而展开由一支 OnFocus
// 信号驱动，喂给一个动画高度。链接自己带着那个动画高度（不只是一条裁剪带），
// 因为 tester 读的是元素的显示框，祖先的裁剪并不会把它缩小：零高度的链接才是
// 无障碍检查在找的那个收起状态。
func SkipLink(label string, target *ui.Element) (link ui.Element) {
	c := ui.Current()
	if label == "" || target == nil {
		panic(fmt.Sprintf("navigation: SkipLink %q needs a label and a target", label))
	}
	t := ui.Untrack(c.Theme)
	// 在流程中：Tab 最后到达绝对元素。
	bar := ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip))
	focused := ui.NewSignal(false)
	k := ui.AnimateTo(func() float32 { return unit(focused.Get()) }, ui.Snappy)
	bar.Children(func() {
		link = kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Margin(t.Space(1)), s.Padding(0, t.Space(3)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius),
			s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
			s.Height(func() float32 { return k.Get() * t.Space(9) }),
			s.Opacity(func() float32 { return k.Get() })))
		link.OnFocus(focused.Set)
		link.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
		kit.Click(link, sound.Tap, func() {
			if (*target).Valid() {
				(*target).Focus()
			}
			kit.Log("SkipLink", "jumped")
		})
	})
	return link
}
