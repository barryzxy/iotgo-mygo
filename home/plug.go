package home

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PlugOptions word the plug; zero Today hides the day's use.
type PlugOptions struct {
	Room, Watts, Used, Switch string
	Today                     float64
}

// Plug switches an outlet, showing its draw; cue Toggle.
func Plug(name string, on *bool, watts float64, o PlugOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || on == nil || !(watts >= 0 && watts <= 1e5) || !(o.Today >= 0 && o.Today <= 1e6) {
		panic(fmt.Sprintf("home: Plug %q needs an on state, 0 to 1e5 watts and 0 to 1e6 kWh today", name))
	}
	def(&o.Watts, "%s W")
	def(&o.Used, "%s kWh today")
	def(&o.Switch, "Switch %s")
	t := ui.Untrack(c.Theme)
	onSig := ptr(on)
	root := card().Style(s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile(func() string {
				// The starting mark; lit below is the binding that follows on.
				if onSig.Peek() {
					return "plug-zap"
				}
				return "plug"
			}(), s.Palette.Warning, t.Space(11), onSig.Get)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(name).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					kit.Numeric(func() string {
						draw := 0.0
						if onSig.Get() {
							draw = watts
						}
						return fmt.Sprintf(o.Watts, strconv.FormatFloat(draw, 'f', 1, 64))
					}).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold),
						s.TextColor(ui.AnimateColorTo(func() s.Color {
							return t.TextMuted.Mix(t.Warning, unit(onSig.Get()))
						}, ui.Snappy).Get), s.MinWidth(0), s.SingleLine(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					if o.Today > 0 {
						kit.Muted(fmt.Sprintf(o.Used, strconv.FormatFloat(o.Today, 'f', 2, 64))).Style(s.FontSize(t.Rem(0.72)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					}
				})
				if o.Room != "" {
					kit.Muted(o.Room).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
			})
			sw := toggle(fmt.Sprintf(o.Switch, name), onSig.Get).Key("switch")
			sw.OnClick(func() {
				onSig.Set(!onSig.Get())
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("Plug", "switched", "on", onSig.Get())
			})
		})
	})
	return root
}
