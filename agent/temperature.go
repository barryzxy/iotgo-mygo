package agent

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TemperatureOptions name the slider, its ends and its middle.
type TemperatureOptions struct {
	Label, Precise, Balanced, Creative string
}

// Temperature 是一根滑块，从 Precise 一路到 Creative。
func Temperature(value *float64, o TemperatureOptions) ui.Element {
	if value == nil || !(*value >= 0 && *value <= 1) {
		panic("agent: Temperature needs a value from 0 to 1")
	}
	def(&o.Label, "Temperature")
	def(&o.Precise, "Precise")
	def(&o.Balanced, "Balanced")
	def(&o.Creative, "Creative")
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 初值信号接不到宿主回填；镜像让滑块、档位与数值共用同一路状态，通知仍只来自用户输入。
	val := kit.MirrorPtr(value)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Role(ui.RoleGroup).Label(o.Label)
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(o.Label).Style(s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true))
			kit.Muted(func() string {
				switch {
				case val.Get() < 0.34:
					return o.Precise
				case val.Get() > 0.66:
					return o.Creative
				default:
					return o.Balanced
				}
			}).Style(s.FontSize(t.Rem(0.8))).ContentTransition(ui.ContentTransition{})
			kit.Numeric(func() string { return fmt.Sprintf("%.2f", val.Get()) }).Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12)))
		})
		sl := ui.Slider(val, 0, 1).Label(o.Label).Style(s.Width(s.Fill))
		sl.OnChange(func() {
			*value = val.Get()
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("Temperature", "changed", "value", *value)
		})
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			kit.Muted(o.Precise).Style(s.FontSize(t.Rem(0.75)), s.Grow(1))
			kit.Muted(o.Creative).Style(s.FontSize(t.Rem(0.75)))
		})
	})
}
