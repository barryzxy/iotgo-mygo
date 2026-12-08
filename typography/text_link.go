package typography

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// link builds a text link with an animated underline.
func link(label, url string, external bool) ui.Element {
	c := ui.Current()
	if label == "" || url == "" {
		panic("typography: link needs a label and URL")
	}
	t := ui.Untrack(c.Theme)
	root := ui.ButtonBase().Role(ui.RoleLink).Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.TextColor(s.Palette.Accent))
	// 悬停不再是每帧的询问：把它记成信号，动画值跟着它走，元素再跟着动画值走。
	over := ui.NewSignal(false)
	hover := ui.AnimateTo(func() float32 { return unit(over.Get()) }, ui.Snappy)
	root.OnHover(func(in bool) { over.Set(in) })
	// 下划线是 Draw 画的，动画值在绘制回调里只能 Peek；谁替它索要帧，就得在它移动时重绘，
	// 这正是文档给 Draw 用的组合（ui.Watch 值 + Repaint）。
	ui.Watch(hover.Get, func(_, _ float32) { root.Repaint() })
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if k := hover.Peek(); k > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W * k, H: 1}, s.Palette.Accent, 0)
		}
	})
	root.Children(func() {
		ui.Text(label)
		if external {
			arrow := ui.Icon(icon.Must("arrow-up-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			// 位移在 1.0 是属性而不是方法，跟着同一个动画值读，箭头才与下划线同步。
			arrow.Style(s.X(func() float32 { return 2 * hover.Get() }))
		}
	})
	kit.Click(root, sound.Tap, func() {
		c.OpenURL(url)
	})
	return root
}

// TextLink is a link whose underline grows on hover.
func TextLink(label, url string) ui.Element {
	return link(label, url, false)
}
