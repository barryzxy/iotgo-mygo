package chat

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MessageTime shows a message's time on hover.
func MessageTime(at time.Time, content func()) ui.Element {
	c := ui.Current()
	if at.IsZero() || content == nil {
		panic("chat: MessageTime needs a time and content")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End))
	rootHot := kit.Hover(root)
	// 悬停才浮出时间：补间值读 hover，LiveOpacity 在绘制时跟上，不重排。
	show := ui.AnimateTo(func() float32 { return unit(rootHot.Get()) }, ui.Snappy)
	return root.Children(func() {
		content()
		kit.Muted(when(at)).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true)).Style(ui.LiveOpacity(show))
	})
}
