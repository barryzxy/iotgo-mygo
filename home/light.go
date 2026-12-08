package home

import (
	"fmt"
	"math"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LightOptions word the light; Tones are warm, daylight and cool.
type LightOptions struct {
	Room, Off, Level, Brightness, Switch string
	Tones                                [3]string
}

// Light switches a lamp, dims and tints it; cue Toggle.
func Light(name string, on *bool, level *float64, tone *int, o LightOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || on == nil || level == nil || tone == nil {
		panic(fmt.Sprintf("home: Light %q needs a name, an on state, a level and a tone", name))
	}
	if !(*level >= 0.01 && *level <= 1) || *tone < 0 || *tone > 2 {
		panic(fmt.Sprintf("home: Light %q needs a level of 0.01 to 1 and a tone of 0 to 2", name))
	}
	def(&o.Off, "Off")
	def(&o.Level, "%d%%")
	def(&o.Brightness, "Brightness")
	def(&o.Switch, "Switch %s")
	for i, s := range [...]string{"Warm", "Daylight", "Cool"} {
		def(&o.Tones[i], s)
	}
	t := ui.Untrack(c.Theme)
	onSig := ptr(on)
	levelSig := ptr(level)
	toneSig := ptr(tone)
	inks := [3]style.Color{style.Palette.Warning, t.Warning.Mix(t.Background, 0.55), style.Palette.Accent}
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			ui.Icon(func() *ui.SVG {
				if onSig.Get() {
					return icon.Must("lightbulb")
				}
				return icon.Must("lightbulb-off")
			}).Style(style.Width(t.Space(11)), style.Height(t.Space(11)), style.NoShrink(true)).
				ContentTransition(ui.ContentTransition{}).
				Style(style.TextColor(ui.AnimateColorTo(func() style.Color {
					return t.TextMuted.Mix(inks[toneSig.Get()], unit(onSig.Get()))
				}, ui.Snappy).Get))
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				ui.Text(name).Style(style.FontSize(t.Rem(0.92)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				if o.Room != "" {
					kit.Muted(o.Room).Style(style.FontSize(t.Rem(0.72)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				}
			})
			kit.Numeric(func() string {
				if onSig.Get() {
					return fmt.Sprintf(o.Level, int(math.Round(levelSig.Get()*100)))
				}
				return o.Off
			}).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.NoShrink(true),
				style.TextColor(ui.AnimateColorTo(func() style.Color {
					return t.TextMuted.Mix(t.Text, unit(onSig.Get()))
				}, ui.Snappy).Get)).
				ContentTransition(ui.ContentTransition{Numeric: true}).Key("state")
			sw := toggle(fmt.Sprintf(o.Switch, name), onSig.Get).Key("switch")
			sw.OnClick(func() {
				onSig.Set(!onSig.Get())
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("Light", "switched", "on", onSig.Get())
			})
		})
		slider := ui.Slider(levelSig, 0.01, 1).Step(0.01).Label(o.Brightness).Style(style.Width(style.Fill))
		slider.Disabled(func() bool { return !onSig.Get() })
		slider.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("Light", "dimmed", "percent", int(math.Round(levelSig.Get()*100)))
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			for i, tn := range o.Tones {
				b := kit.Press(ui.ButtonBase().Label(tn).Style(
					style.Grow(1), style.Basis(0), style.MinWidth(0), style.Padding(t.Space(1.5), t.Space(2)), style.Radius(999),
				))
				b.Checked(func() bool { return toneSig.Get() == i })
				b.Disabled(func() bool { return !onSig.Get() })
				hover := wireHover(b)
				b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color {
					return t.Border.Mix(t.Accent, unit(toneSig.Get() == i))
				}, ui.Snappy).Get))
				b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
					return t.Background.Mix(t.SurfaceHover, unit(hover.Get())).Mix(t.Accent, 0.08*unit(toneSig.Get() == i))
				}, ui.Snappy).Get))
				b.Children(func() {
					ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
						ui.Box().Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5))).Style(style.NoShrink(true), style.Radius(999), style.Background(inks[i]))
						ui.Text(tn).Style(style.FontSize(t.Rem(0.74)), style.MinWidth(0), style.SingleLine(true))
					})
				})
				b.OnClick(func() {
					if toneSig.Get() != i {
						toneSig.Set(i)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Light", "tone", "index", i)
					}
				})
			}
		})
	})
	return root
}
