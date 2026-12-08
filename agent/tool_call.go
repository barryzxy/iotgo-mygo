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

// ToolCallOptions word the states and the input heading.
type ToolCallOptions struct {
	Pending, Running, Done, Failed, Input string
}

// ToolCall shows a tool name, arguments and status; it expands.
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
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		head = ui.ButtonBase().Label(name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3))).Checked(func() bool { return *open })
		headHot := wireHover(head)
		head.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(headHot.Get())) }, ui.Snappy).Get))
		head.Children(func() {
			ui.DynamicOn(sgen.Get, func(int) {
				mark(state())
				ui.Icon(icon.Must("wrench")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontWeight(s.Bold), s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.NoShrink(true), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(args).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.SingleLine(true))
				stateBadge(state(), o.Pending, o.Running, o.Done, o.Failed)
				ch := ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				turn := ui.AnimateTo(func() float32 { return unit(*open) }, ui.Snappy)
				ch.Style(s.Rotate(func() float32 { return 180 * turn.Get() }))
			})
		})
		layout.Collapse(func() bool { _ = ogen.Get(); return *open }, func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Style(s.Padding(t.Space(2), t.Space(3), t.Space(3))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Input).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
				text := args
				if text == "" {
					text = "{}"
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
