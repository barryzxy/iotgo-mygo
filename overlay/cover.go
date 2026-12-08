package overlay

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// fadeOut fades a veil away as it goes.
var fadeOut = s.Of(
	s.Exit(s.Opacity(0)),
	ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true}),
)

// cover veils content in one cell, disabling it. on is a signal so the veil
// follows the host's flag after the view has run its single pass.
func cover(root ui.Element, on *ui.Signal[bool], blur float32, content, veil func()) {
	root.Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill)).Children(func() {
			body := ui.Box().Key("content").Style(s.ColumnStart(1), s.RowStart(1)).Disabled(on)
			body.Style(s.Blur(ui.AnimateTo(func() float32 { return blur * unit(on.Get()) }, ui.Smooth).Get)).Children(content)
			ui.Show(on, func() {
				v := ui.Column().Key("veil").Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), fadeOut)
				kit.Arrive(v, s.Transform{}, 0).Children(veil)
			})
		})
	})
}

// card is a centered panel: icon, title, text, then actions.
func card(title, text, glyph string, actions func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(s.Width(t.Space(72)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(2)), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.
		Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Role(ui.RoleGroup).Label(title).Children(func() {
		ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12))).Children(func() {
			ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
		})
		ui.Text(title).Style(s.FontWeight(s.Bold))
		if text != "" {
			kit.Muted(text).Style(s.TextAlign(s.Center))
		}
		actions()
	})
}
