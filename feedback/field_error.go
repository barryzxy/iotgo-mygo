package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FieldError is error text that shakes in; empty shows nothing.
func FieldError(message string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	shown := ui.NewSignal("")
	runs := ui.NewSignal(uint64(0))
	if message != shown.Get() {
		shown.Set(message)
		if message != "" {
			runs.Set(runs.Get() + 1)
		}
	}
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		ui.Show(func() bool { return message != "" }, func() {
			ui.DynamicOn(runs.Get, func(uint64) {
				row := ui.Row().Style(s.Gap(t.Space(1.5)), s.TextColor(s.Palette.Danger)).Role(ui.RoleStatus).Label(message).Key("error")
				kit.Arrive(row, s.Transform{}, 0).Style(collapse)
				shakeAnim := ui.Keyframes(shake)
				row.Style(s.X(func() float32 { return shakeAnim.Get() })).Children(func() {
					ui.Icon(icon.Must("circle-alert")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					ui.Text(message).Style(s.FontSize(t.Rem(0.85)))
				})
			})
		})
	})
}