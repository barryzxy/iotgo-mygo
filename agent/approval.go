package agent

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Decision 是an Approval's outcome。
type Decision uint8

// Decisions.
const (
	Undecided Decision = iota
	Allowed
	Denied
)

// ApprovalOptions name the title, buttons and outcomes.
type ApprovalOptions struct {
	Title, Allow, Deny, Allowed, Denied string
}

// Approval asks "allow this action?" with Allow and Deny.
func Approval(tool, action, reason string, decision *Decision, o ApprovalOptions) (root, allow, deny ui.Element) {
	c := ui.Current()
	if tool == "" || action == "" || decision == nil || *decision > Denied {
		panic(fmt.Sprintf("agent: Approval %q needs a tool, an action and a decision", tool))
	}
	def(&o.Title, "Allow this action?")
	def(&o.Allow, "Allow")
	def(&o.Deny, "Deny")
	def(&o.Allowed, "Allowed")
	def(&o.Denied, "Denied")
	t := ui.Untrack(c.Theme)
	root = kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup).Label(o.Title)
	dgen := extGen(func() Decision { return *decision })
	// 边框颜色的读数里要有 dgen（extGen 把 *decision 的变更落成信号）：不读它，这条
	// AnimateColorTo 在装配期登记完就再不跑，用户点了 Allow/Deny，边框还停在待定的橙色。
	root.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
		_ = dgen.Get()
		return t.Warning.Mix(t.Border, unit(*decision != Undecided))
	}, ui.Snappy).Get))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("shield-alert", s.Palette.Warning, t.Space(9))
			ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(o.Title).Style(s.FontWeight(s.Bold))
				kit.Muted(tool).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.SingleLine(true))
			})
		})
		ui.Text(action).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Surface))
		if reason != "" {
			kit.Muted(reason).Style(s.FontSize(t.Rem(0.85)), s.Wrap(true))
		}
		ui.Box().Style(s.Width(s.Fill)).Children(func() {
			ui.DynamicOn(dgen.Get, func(int) {
				if *decision != Undecided {
					text, glyph, ink := o.Allowed, "circle-check", s.Palette.Success
					if *decision == Denied {
						text, glyph, ink = o.Denied, "circle-x", s.Palette.Danger
					}
					done := ui.Row().Key(*decision).Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(ink))
					kit.Arrive(done, s.Transform{Y: t.Space(1)}, 0).Children(func() {
						ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
						ui.Text(text).Style(s.FontWeight(s.Bold))
					})
					return
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
					deny = kit.Press(ui.ButtonBase().Label(o.Deny).Style(s.Padding(t.Space(1.5), t.Space(4)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
					denyHot := wireHover(deny)
					deny.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(denyHot.Get())) }, ui.Snappy).Get)).
						Children(func() { ui.Text(o.Deny).Style(s.NoShrink(true)) })
					allow = kit.Press(ui.ButtonBase().Label(o.Allow).Style(s.Padding(t.Space(1.5), t.Space(4)), s.Radius(t.Radius)))
					allowHot := wireHover(allow)
					allow.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(allowHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).Children(func() { ui.Text(o.Allow).Style(s.FontWeight(s.Bold), s.NoShrink(true)) })
					allow.OnClick(func() {
						*decision = Allowed
						bumpList(dgen)
						root.SetChanged()
						sound.Play(sound.Success)
						kit.Log("Approval", "allowed")
					})
					deny.OnClick(func() {
						*decision = Denied
						bumpList(dgen)
						root.SetChanged()
						sound.Play(sound.Close)
						kit.Log("Approval", "denied")
					})
				})
			})
		})
	})
	return root, allow, deny
}
