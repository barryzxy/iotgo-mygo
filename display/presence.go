package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Presence 是一枚状态圆点加调用方给的文字。
func Presence(status func() PresenceStatus, label func() string) ui.Element {
	c := ui.Current()
	st, text := status(), label()
	if st < PresenceOffline || st > PresenceBusy || text == "" {
		panic("display: Presence needs a status and label")
	}
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
		dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999))
		// 底色直接绑到调用方那个读数上，而不是套一层补间：给一个当场就答完的
		// getter 挂 AnimateColorTo，等于多养一座永不更新的观察者（拿固定状态的名录
		// 一跑就被巡检报成静态效应）。换态那一下另有文字自己的 ContentTransition。
		dot.Style(s.Background(func() s.Color {
			switch status() {
			case PresenceOnline:
				return s.Palette.Success
			case PresenceAway:
				return s.Palette.Warning
			case PresenceBusy:
				return s.Palette.Danger
			default:
				return s.Palette.TextMuted
			}
		}))
		ui.Text(label).ContentTransition(ui.ContentTransition{})
	})
}
