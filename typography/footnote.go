package typography

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Footnote 是a superscript number with a popover note。
func Footnote(number int, note string, open *ui.Signal[bool]) ui.Element {
	c := ui.Current()
	if number <= 0 || open == nil {
		panic("typography: Footnote needs a number and open state")
	}
	t := ui.Untrack(c.Theme)
	kit.TrackOpen(open)
	root := ui.Row().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		anchor := ui.ButtonBase().Label("Footnote " + strconv.Itoa(number)).Style(s.TextColor(s.Palette.Accent))
		kit.Press(anchor).Children(func() {
			// 上标靠 s.Y 抬起来：变换在 1.0 是属性，不再是链上的 Translate。
			ui.Text(strconv.Itoa(number)).Style(s.FontSize(t.Rem(0.75)), s.Y(-4))
		})
		kit.Click(anchor, sound.Open, func() {
			open.Set(!open.Peek())
			// 用户自己按的那一下才算变更：SetChanged 是给 root.OnChange 的绑定用的，
			// 由 Popover 关掉的那次在下面 Watch 里补，两边各报一次，不会重复。
			root.SetChanged()
			kit.Log("Footnote", "toggled", "open", open.Peek())
		})
		// Popover 自己管开合（点外面、按 Escape 都会把信号写成 false），
		// 旧的 panel.Dismissed() 每帧询问在 1.0 没有对应物，只能盯住信号补上变更通知。
		ui.Popover(anchor, open, func(panel ui.Element) {
			ui.Text(note).Style(s.MaxWidth(t.Rem(24)))
		})
		ui.Watch(open.Get, func(v, was bool) {
			// 首次 apply 的 prev 是零值：挂载时本就关着，不算「刚关掉」。
			if was && !v {
				root.SetChanged()
				kit.Log("Footnote", "closed")
			}
		})
	})
}
