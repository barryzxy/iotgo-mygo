package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MorphingPopoverOptions tunes the trigger, panel and morph spring.
type MorphingPopoverOptions struct {
	Width                    float32
	Radius                   float32
	Stiffness, Damping, Mass float64
}

// MorphingPopover is a compact trigger that springs open into a floating panel.
func MorphingPopover(open *bool, triggerLabel string, content func(), o MorphingPopoverOptions) ui.Element {
	t := ui.Untrack(ui.Current().Theme)
	if o.Width <= 0 {
		o.Width = 280
	}
	if o.Radius <= 0 {
		o.Radius = 10
	}
	local := false
	if open == nil {
		open = &local
	}
	shown := ui.NewSignal(*open)
	kit.TrackOpen(shown)
	ui.Watch(shown.Get, func(v, _ bool) { *open = v })

	trigger := ui.Box().Style(s.Padding(7, 14), s.Radius(8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)))
	trigger.OnClick(func() { shown.Set(!shown.Get()) })
	trigger.Children(func() {
		ui.Text(triggerLabel).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(s.Palette.Text), s.SingleLine(true))
	})

	sp := ui.SpringOptions{Stiffness: orFloat(o.Stiffness, 340), Damping: orFloat(o.Damping, 28), Mass: orFloat(o.Mass, 0.65)}
	prog := ui.Spring(func() float32 { return unit(shown.Get()) }, sp)
	if still() {
		prog = ui.AnimateTo(func() float32 { return unit(shown.Get()) }, ui.Snappy)
	}

	ui.PopoverBase(trigger, shown, func(panel ui.Element) {
		panel.Style(s.Width(o.Width), s.Radius(o.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Padding(14), s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: -8, Color: shadowInk(t)}), ui.LiveOpacity(prog.Get), s.ScaleX(func() float32 { p := prog.Get(); return 0.90 + 0.10*p }), s.ScaleY(func() float32 { p := prog.Get(); return 0.90 + 0.10*p }), s.Y(func() float32 { return (1 - prog.Get()) * -6 })).Children(func() {
			if content != nil {
				content()
			}
		})
	})

	// 同 MorphingDialog：shown 带着宿主的开合状态装配，比零值会把「本来开着」当成刚翻开
	// 一次；只写不读的 was 一并删掉。上面那条把值镜像回 *open 的 Watch 留在原处，它要的
	// 就是每趟都对齐宿主指针。
	kit.WhenMoved(shown.Get, func(v, _ bool) {
		if v {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
	})

	return trigger
}

// shadowInk picks a drop shadow tint that suits the theme's background.
func shadowInk(t *ui.Theme) s.Color {
	if t.Dark {
		return s.RGB(0, 0, 0).Alpha(0.45)
	}
	return s.RGB(9, 9, 11).Alpha(0.20)
}
