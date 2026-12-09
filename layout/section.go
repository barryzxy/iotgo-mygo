package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Section is a muted heading, a hairline and body.
//
// 那条发丝是静止的，不做「从左抽长」的进场。这里原来是 growScaleX()：在装配闭包里
// ui.Keyframes 现造一条动画值挂在 ScaleX 上，于是每重装配一次就重播一遍——宿主连着
// 端口时每半秒推一格 rev、整页重来，右栏每条 Section 的发丝就跟着闪个不停，看上去
// 像「横线一直在渲染」。
//
// 换成 s.Enter 也留不住这段进场：引擎只在「父件上一帧就在」时才播进场
// （ui/transition.go），而发丝是跟着 Section 自己那层 Column 一起出生的，父件本来
// 不在，进场就被跳过。一段只在「不该重播的时机」才重播的动画，宁可不要。
func Section(title string, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.Gap(t.Space(2))).Children(func() {
		kit.Muted(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)))
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
		ui.Column().Style(s.Gap(t.Space(2))).Children(content)
	})
}
