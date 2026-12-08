package choice

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func iconToggle(component, label, off, on string, value *bool, lift float32) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("choice: " + component + " needs a label and state")
	}
	glyphs := [2]*ui.SVG{icon.Must(off), icon.Must(on)}
	t := ui.Untrack(c.Theme)
	state := ptrBool(value)
	b := ui.ToggleBase(state).Label(label).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Radius(t.Radius))
	b.Style(s.Dynamic(func() s.Attr {
		if state.Get() {
			return s.Of(s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
		}
		return s.Of(s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))
	}), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
	y := ui.AnimateTo(func() float32 {
		if state.Get() {
			return -lift
		}
		return 0
	}, ui.Bouncy)
	idx := ui.AnimateTo(func() float32 { return unit(state.Get()) }, ui.Snappy)
	kit.Press(b).Children(func() {
		// 图标跟着插值走：交换发生在动画落定那刻，和旧写法一样。读法交给 Icon，它才跟动。
		ui.Icon(func() *ui.SVG {
			i := int(idx.Get())
			if i > 1 {
				i = 1
			}
			if i < 0 {
				i = 0
			}
			return glyphs[i]
		}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Y(func() float32 { return y.Get() }), ui.Animate(&ui.Transition{Pose: true, Animation: ui.Bouncy}))
	})
	kit.Change(b, sound.Toggle, func() {
		kit.Log(component, "toggled", "on", state.Get())
	})
	return b
}

// IconToggle is a pressable icon that swaps when toggled.
func IconToggle(label, offIcon, onIcon string, on *bool) ui.Element {
	return iconToggle("IconToggle", label, offIcon, onIcon, on, 0)
}
