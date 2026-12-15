package navigation

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BackLink 是箭头加标签；悬停会轻推它。箭头的滑动读一支跟随悬停信号
// （wireHover）的 spring，所以视图只跑一趟之后它依旧反应得动：
// 1.0 里已经没有裸的 b.Hovered() 轮询了。
func BackLink(label string) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("navigation: BackLink needs a label")
	}
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius), s.TextColor(s.Palette.
		Accent)))
	hot := wireHover(b)
	back := float32(-1)
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		back = 1
	}
	nudge := ui.Spring(func() float32 { return unit(hot.Get()) }, ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.3})
	b.Children(func() {
		ui.Icon(icon.Must("arrow-left")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).
			Style(s.X(func() float32 { return back * t.Space(1) * nudge.Get() }))
		ui.Text(label)
	})
	kit.Click(b, sound.Tap, func() {})
	return b
}
