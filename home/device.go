package home

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeviceOptions word the tile; Switch takes the name.
type DeviceOptions struct{ Room, On, Off, Switch string }

// Device is a tile that switches one device; cue Toggle.
func Device(name, mark string, on *bool, o DeviceOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || mark == "" || on == nil {
		panic(fmt.Sprintf("home: Device %q needs a name, an icon and an on state", name))
	}
	def(&o.On, "On")
	def(&o.Off, "Off")
	def(&o.Switch, "Switch %s")
	t := ui.Untrack(c.Theme)
	onSig := ptr(on)
	b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Switch, name)).Checked(onSig.Get).Style(
		s.Direction(s.Vertical), s.MinWidth(0), s.Gap(t.Space(3)), s.Padding(t.Space(3.5)),
		s.Radius(t.Radius*1.5), s.Align(s.Stretch),
	))
	kit.Arrive(b, s.Transform{Y: t.Space(2)}, 0)
	b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
		return t.Border.Mix(t.Accent, 0.5*unit(onSig.Get()))
	}, ui.Snappy).Get))
	hover := wireHover(b)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return t.Background.Mix(t.SurfaceHover, 0.6*unit(hover.Get())).Mix(t.Accent, 0.07*unit(onSig.Get()))
	}, ui.Snappy).Get))
	b.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start)).Children(func() {
			tile(mark, s.Palette.Accent, t.Space(10), onSig.Get)
			ui.Spacer()
			track := ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(4.5))).Style(s.NoShrink(true), s.Radius(999))
			track.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.SurfaceHover.Mix(t.Accent, unit(onSig.Get()))
			}, ui.Snappy).Get))
			knob := ui.AnimateTo(func() float32 { return unit(onSig.Get()) }, ui.Snappy)
			pad := t.Space(0.5)
			track.Draw(func(p *ui.Painter, r ui.Rect) {
				d := r.H - 2*pad
				// Paint follows no signal; the spring asks its own frames.
				p.Fill(ui.Rect{X: r.X + pad + knob.Peek()*(r.W-r.H), Y: r.Y + pad, W: d, H: d}, s.Palette.Background, d/2)
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(name).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Text(func() string {
					if onSig.Get() {
						return o.On
					}
					return o.Off
				}).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold),
					s.TextColor(ui.AnimateColorTo(func() s.Color {
						return t.TextMuted.Mix(t.Accent, unit(onSig.Get()))
					}, ui.Snappy).Get), s.NoShrink(true))
				if o.Room != "" {
					kit.Muted(o.Room).Style(s.FontSize(t.Rem(0.72)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				}
			})
		})
	})
	b.OnClick(func() {
		onSig.Set(!onSig.Get())
		b.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Device", "switched", "on", onSig.Get())
	})
	return b
}
