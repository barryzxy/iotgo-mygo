package agent

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToolCallOptions 文案化states and the input heading。
type ToolCallOptions struct {
	Pending, Running, Done, Failed, Input string
}

// ToolCall 显示a tool name, arguments and status；it expands.。
func ToolCall(name, args string, state func() StepState, open *bool, o ToolCallOptions) ui.Element {
	c := ui.Current()
	if name == "" || open == nil || state == nil || state() > StepFailed {
		panic(fmt.Sprintf("agent: ToolCall %q needs a name, open and a known state, got %d", name, state()))
	}
	def(&o.Pending, "Pending")
	def(&o.Running, "Running")
	def(&o.Done, "Done")
	def(&o.Failed, "Failed")
	def(&o.Input, "Input")
	t := ui.Untrack(c.Theme)
	sgen := extGen(state)
	ogen := extGen(func() bool { return *open })
	root := ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip))
	var head ui.Element
	root.Children(func() {
		head = ui.ButtonBase().Label(name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3))).Checked(func() bool { return *open })
		headHot := wireHover(head)
		head.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(headHot.Get())) }, ui.Snappy).Get))
		head.Children(func() {
			ui.DynamicOn(sgen.Get, func(int) {
				mark(state())
				ui.Icon(icon.Must("wrench")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(name).Style(s.FontWeight(s.Bold), s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.NoShrink(true), s.SingleLine(true))
				kit.Muted(args).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.SingleLine(true))
				stateBadge(state(), o.Pending, o.Running, o.Done, o.Failed)
				ch := ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				// 读数里要有 ogen：补间只在装配期登记一次，不读信号就再也不会跑第
				// 二次，面板开了箭头还指着下（与 Reasoning、ToolResult 同一处坑）。
				turn := ui.AnimateTo(func() float32 { _ = ogen.Get(); return unit(*open) }, ui.Snappy)
				ch.Style(s.Rotate(func() float32 { return 180 * turn.Get() }))
			})
		})
		layout.Collapse(func() bool { _ = ogen.Get(); return *open }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Style(s.Padding(t.Space(2), t.Space(3), t.Space(3))).Children(func() {
				kit.Muted(o.Input).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
				text := args
				if text == "" {
					text = "{}"
				}
				ui.Text(text).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
					Surface))
			})
		})
	})
	head.OnClick(func() {
		*open = !*open
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("ToolCall", "open", *open)
	})
	return root
}
