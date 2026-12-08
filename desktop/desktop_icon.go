package desktop

import (
	"fmt"
	"math"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DesktopIcon selects on click; opening bumps opened; cue Open.
func DesktopIcon(name, mark string, selected *bool, opened *int) ui.Element {
	if strings.TrimSpace(name) == "" || mark == "" || selected == nil || opened == nil || *opened < 0 {
		panic(fmt.Sprintf("desktop: DesktopIcon %q needs an icon, a selection and an open count of 0 or more", name))
	}
	t := theme()
	// 选中是双向的：点它和 app 从外面改，都要落到同一份状态上。
	sel := host(selected)
	on := func() bool { return sel.Get() }
	b := ui.ButtonBase().Label(name).Style(s.Width(t.Space(22)), s.Padding(t.Space(1.5)), s.Radius(t.Radius), s.Align(s.Center))
	bHot := kit.Hover(b)
	kit.Arrive(b, s.Transform{Scale: 0.85}, 0)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return t.Border.Alpha(0.4 * unit(bHot.Get() && !on()))
	}, ui.Snappy).Get))
	b.Children(func() {
		ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			ic := tile(mark, t.Accent, t.Space(12)).Style(s.Radius(t.Radius * 1.5))
			ic.Style(s.BorderWidth(2), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Accent.Alpha(unit(on())) }, ui.Snappy).Get))
			label := ui.Text(name).Style(s.FontSize(t.Rem(0.74)), s.TextAlign(s.Center), s.MaxWidth(t.Space(19)), s.MaxLines(2), s.Padding(0, t.Space(1)), s.Radius(t.Radius*0.5))
			label.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Alpha(unit(on())) }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.AccentText, unit(on())) }, ui.Snappy).Get))
		})
	})
	// 双击打开、单击选中，都在按下事件里就地判断：1.0 的视图不再回头看这一帧
	// 被点过没有，双击的判据是事件自带的点击数。
	open := func() {
		if *opened >= math.MaxInt {
			return
		}
		*opened++
		sel.Set(true)
		b.SetChanged()
		sound.Play(sound.Open)
		kit.Log("DesktopIcon", "opened")
	}
	b.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerPress || ev.Button != 0 {
			return
		}
		if ev.Clicks == 2 {
			open()
			return
		}
		if !on() {
			sel.Set(true)
			b.SetChanged()
			sound.Play(sound.Select)
			kit.Log("DesktopIcon", "selected")
		}
	})
	// 键盘与双击同义：选中的图标上回车即打开。
	b.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyEnter || !on() {
			return false
		}
		open()
		return true
	})
	return b
}
