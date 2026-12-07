package chat

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LocationMessage is a map tile with pin and address.
func LocationMessage(address string) ui.Element {
	c := ui.Current()
	if address == "" {
		panic("chat: LocationMessage needs an address")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(70)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Width(t.Space(70)), s.Overflow(s.Clip), s.Radius(t.Radius*2), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.
		Surface)).Role(ui.RoleGroup).Label(address)
	return root.Children(func() {
		tile := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(2), s.Align(s.Center), s.Justify(s.Center))
		tile.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, s.Palette.SurfaceHover.Alpha(0.5), 0)
			for i := 1; i < 5; i++ {
				x := r.X + r.W*float32(i)/5
				p.Line(x, r.Y, x, r.Y+r.H, 1, s.Palette.Border.Alpha(0.6))
			}
			for i := 1; i < 3; i++ {
				y := r.Y + r.H*float32(i)/3
				p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Border.Alpha(0.6))
			}
		}))
		tile.Children(func() {
			pin := ui.Icon(icon.Must("map-pin")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Danger))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(pin, s.Transform{Y: -t.Space(3)}, 0)
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3))).Children(func() {
			ui.Icon(icon.Must("map-pin")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(address).Style(s.FontSize(t.Rem(0.9)))
		})
	})
}
