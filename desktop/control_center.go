package desktop

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Controls are the quick settings ControlCenter edits.
type Controls struct {
	Wifi, Bluetooth, Focus, Dark bool
	Volume, Brightness           float64
}

// ControlCenterOptions name the four toggles, the sliders and states.
type ControlCenterOptions struct {
	Toggles                     [4]string
	Volume, Brightness, On, Off string
}

// ControlCenter has quick toggles and sliders; cue Toggle.
func ControlCenter(s *Controls, o ControlCenterOptions) ui.Element {
	for i, d := range [4]string{"Wi-Fi", "Bluetooth", "Focus", "Dark mode"} {
		def(&o.Toggles[i], d)
	}
	def(&o.Volume, "Sound")
	def(&o.Brightness, "Display")
	def(&o.On, "On")
	def(&o.Off, "Off")
	if s == nil {
		panic("desktop: ControlCenter needs controls")
	}
	share("ControlCenter", o.Volume, float32(s.Volume))
	share("ControlCenter", o.Brightness, float32(s.Brightness))
	t := theme()
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Padding(t.Space(3)), style.Radius(t.Radius*2), style.Background(t.SurfaceHover), style.BorderWidth(1), style.BorderColor(t.
		Border), style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.12)})).Role(ui.RoleGroup)
	kit.Arrive(root, style.Transform{Scale: 0.96}, 0)
	root.Children(func() {
		grid := ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2)))
		grid.Children(func() {
			for i, p := range [4]*bool{&s.Wifi, &s.Bluetooth, &s.Focus, &s.Dark} {
				mark := [4]string{"wifi", "bluetooth", "moon", "sun-medium"}[i]
				// 开关两头都写：点它改指针，app 从外面改指针 16ms 后回到画面。
				want := host(p)
				on := func() bool { return want.Get() }
				b := kit.Press(ui.ButtonBase().Label(o.Toggles[i]).Role(ui.RoleSwitch).Checked(on).Style(style.Padding(t.Space(2)), style.Radius(t.Radius*1.5), style.MinWidth(0)))
				bHot := kit.
					Hover(b)

				b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.Border, 0.4*unit(bHot.Get())) }, ui.Snappy).Get))
				kit.Stagger(grid, b, i).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
						dot := ui.Box().Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999))
						dot.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.SurfaceHover.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
						dot.Children(func() {
							glyph(mark, 16).Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.TextMuted.Mix(t.AccentText, unit(on())) }, ui.Snappy).Get))
						})
						ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
							ui.Text(o.Toggles[i]).Style(style.FontSize(t.Rem(0.78)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
							kit.Muted(func() string {
								if on() {
									return o.On
								}
								return o.Off
							}).Style(style.FontSize(t.Rem(0.7)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true)).ContentTransition(ui.ContentTransition{})
						})
					})
				})
				b.OnClick(func() {
					want.Set(!on())
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("ControlCenter", "toggled", "index", i, "on", !on())
				})
			}
		})
		for i, p := range [2]*float64{&s.Volume, &s.Brightness} {
			label, low, high := o.Volume, "volume-x", "volume-2"
			if i == 1 {
				label, low, high = o.Brightness, "sun", "sun-medium"
			}
			// 滑块只收信号，拖动写信号、Watch 再落到调用者的字段上。
			level := bind(p)
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Padding(t.Space(2.5), t.Space(3)), style.Radius(t.Radius*1.5), style.Background(t.Background)).Children(func() {
				kit.Muted(label).Style(style.FontSize(t.Rem(0.72)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
					glyph(low, 14).Style(style.TextColor(t.TextMuted))
					sl := ui.Slider(level, 0, 1).Step(0.01).Label(label).Style(style.Grow(1), style.MinWidth(0))
					sl.OnChange(func() {
						root.SetChanged()
						sound.Play(sound.Tick)
						kit.Log("ControlCenter", "slid", "index", i, "percent", int(math.Round(level.Peek()*100)))
					})
					glyph(high, 14).Style(style.TextColor(t.TextMuted))
				})
			}).Key(i)
		}
	})
	return root
}
