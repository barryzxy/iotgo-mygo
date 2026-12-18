package color

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorPicker 是一个颜色字段，点开 MyGo 自己的取色器。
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
	// 镜像接回宿主换色，弹层、色样与十六进制共享同一份颜色。
	col := kit.MirrorPtr(value)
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
	// 只记弹层里最后一次用户选择；宿主换色或覆盖用户选择，关闭时都不能响成一次取色。
	// 仍与打开时的颜色比较，所以改回原色不响，拖动期间也保持静默。
	from, picked := *value, *value
	kit.WhenMoved(open.Get, func(now, _ bool) {
		if now {
			from, picked = *value, *value
			return
		}
		if picked != from && *value == picked {
			sound.Play(sound.Select)
			kit.Log("ColorPicker", "picked")
		}
	})
	popover(b, open, col, value, func() { picked = col.Peek() })
	return b
}
