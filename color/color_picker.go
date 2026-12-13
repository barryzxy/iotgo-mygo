package color

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorPicker 是a color field opening MyGo's picker。
func ColorPicker(label string, value *s.Color) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("color: ColorPicker needs a label and a color")
	}
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)),
		s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.Background)))
	hot := kit.Hover(b)
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	// 颜色住进信号：弹层里改的是它，外面这块色块与十六进制跟着变。
	col := ui.NewSignal(*value)
	edge := ui.AnimateColorTo(func() s.Color {
		if open.Get() || hot.Get() {
			return s.Palette.Accent
		}
		return s.Palette.Border
	}, ui.Snappy)
	chev := ui.AnimateTo(func() float32 { return 180 * unit(open.Get()) }, ui.Snappy)
	b.Style(s.BorderWidth(1), s.BorderColor(edge.Get)).Expanded(open.Get).Children(func() {
		swatchOf(col.Get, hexOf(*value), t.Space(5), t.Space(5))
		kit.Numeric(func() string { return hexOf(col.Get()) })
		ui.Icon(icon.Must("chevron-down")).
			Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Rotate(chev.Get))
	})
	b.OnClick(func() { open.Set(!open.Peek()) })
	// 关掉弹层时，颜色真变过才响一声并记一条：开着的时候每次拖动都响太吵。
	// open 是件内信号，装配那一趟它必为 false，旧写法靠 wasOpen 刚建好也是 false 才没
	// 误响——比上一趟是不靠这个巧合：WhenMoved 只认真正的翻动，翻到关就说明刚才开着过，
	// 那份 wasOpen 记账因此多余，撤掉后少一个跨帧状态要维护。
	from := ui.NewSignal(*value)
	kit.WhenMoved(open.Get, func(now, _ bool) {
		if now {
			from.Set(col.Peek())
			return
		}
		if col.Peek() != from.Peek() {
			sound.Play(sound.Select)
			kit.Log("ColorPicker", "picked")
		}
	})
	popover(b, open, col, value)
	return b
}
