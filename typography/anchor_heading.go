package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnchorHeading adds a hover anchor that copies its fragment.
func AnchorHeading(text, anchor string) (root, copyAnchor ui.Element) {
	c := ui.Current()
	if anchor == "" {
		panic("typography: AnchorHeading needs an anchor")
	}
	t := ui.Untrack(c.Theme)
	root = ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)))
	root.Children(func() {
		Heading(text, 2)
		copyAnchor = ui.ButtonBase().Label("Copy anchor").Style(s.TextColor(s.Palette.Accent))
		// 悬停与键盘聚焦都算「该露出锚点了」，两样在 1.0 都是回调，先各自记进信号，
		// 再让一个动画值跟着它们的或走；FocusVisible 仍是每帧的询问，只会在装配时答一次。
		over := ui.NewSignal(false)
		focus := ui.NewSignal(false)
		root.OnHover(func(in bool) { over.Set(in) })
		copyAnchor.OnFocus(func(in bool) { focus.Set(in) })
		show := ui.AnimateTo(func() float32 { return unit(over.Get() || focus.Get()) }, ui.Snappy)
		kit.Press(copyAnchor).Style(ui.LiveOpacity(show)).Children(func() {
			ui.Text("#")
		})
		kit.Click(copyAnchor, sound.Pop, func() {
			c.WriteClipboard("#" + anchor)
		})
	})
	return root, copyAnchor
}
