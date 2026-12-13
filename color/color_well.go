package color

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorWell 是a swatch button that opens MyGo's picker。
func ColorWell(label string, value *s.Color) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("color: ColorWell needs a label and a color")
	}
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(10)),
		s.Height(t.Space(10)), s.NoShrink(true), s.Padding(t.Space(1)), s.Radius(t.Radius),
		s.Background(s.Palette.Background)))
	hot := kit.Hover(b)
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	// 颜色住进信号：弹层里改的是它，外面这块色块跟着变。
	col := ui.NewSignal(*value)
	// 边框在悬停或展开时亮起，用动画色免得一帧跳过去。
	edge := ui.AnimateColorTo(func() s.Color {
		if open.Get() || hot.Get() {
			return s.Palette.Accent
		}
		return s.Palette.Border
	}, ui.Snappy)
	b.Style(s.BorderWidth(1), s.BorderColor(edge.Get)).Expanded(open.Get).Children(func() {
		swatchOf(col.Get, hexOf(*value), t.Space(8), t.Space(8))
	})
	b.OnClick(func() {
		open.Set(!open.Peek())
		if open.Peek() {
			sound.Play(sound.Open)
			kit.Log("ColorWell", "open")
		}
	})
	popover(b, open, col, value)
	return b
}
