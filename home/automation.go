package home

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Rule is a when-then automation; Last is shown as given.
type Rule struct {
	Name, When, Then, WhenIcon, ThenIcon, Last string
}

// AutomationOptions word the rule; Switch takes the name.
type AutomationOptions struct{ When, Then, Switch string }

// Automation shows a when-then rule with a switch; cue Toggle.
func Automation(r Rule, on *bool, o AutomationOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(r.Name) == "" || r.When == "" || r.Then == "" || r.WhenIcon == "" || r.ThenIcon == "" || on == nil {
		panic(fmt.Sprintf("home: Automation %q needs a when, a then, their icons and an on state", r.Name))
	}
	def(&o.When, "When")
	def(&o.Then, "Then")
	def(&o.Switch, "Switch %s")
	t := ui.Untrack(c.Theme)
	onSig := ptr(on)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("workflow", s.Palette.Accent, t.Space(10), onSig.Get)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
				ui.Text(r.Name).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				if r.Last != "" {
					kit.Muted(r.Last).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
			})
			sw := toggle(fmt.Sprintf(o.Switch, r.Name), onSig.Get).Key("switch")
			sw.OnClick(func() {
				onSig.Set(!onSig.Get())
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("Automation", "switched", "on", onSig.Get())
			})
		})
		body := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center))
		body.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 {
			return 0.45 + 0.55*unit(onSig.Get())
		}, ui.Smooth)))
		body.Children(func() {
			step := func(head, text, mark string, ink s.Color) {
				box := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border), s.Background(ink.Alpha(0.05)))
				box.Children(func() {
					ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.14)), s.TextColor(ink)).
						Children(func() { glyph(mark, 16) })
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						kit.Muted(head).Style(s.FontSize(t.Rem(0.64)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						ui.Text(text).Style(s.FontSize(t.Rem(0.82)), s.Width(s.Fill), s.MinWidth(0))
					})
				})
			}
			step(o.When, r.When, r.WhenIcon, s.Palette.Warning)
			glyph("arrow-down", 14).Style(s.TextColor(s.Palette.TextMuted))
			step(o.Then, r.Then, r.ThenIcon, s.Palette.Accent)
		})
	})
	return root
}
