package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SkipLink 在聚焦时打开并将焦点移至目标。
//
// 1.0 中 the focus target is a *ui.Element the caller keeps via .Ref, and the
// 显示由提供动画高度的 OnFocus 信号驱动。链接
// 携带动画高度本身（不仅仅是剪切条），因为测试人员
// 读取元素的显示框，祖先的剪辑不会缩小：a
// 零高度链接是可访问性检查寻找的折叠状态。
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
