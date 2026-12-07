package agent

import (
	"fmt"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SystemPromptOptions tune a SystemPrompt editor.
type SystemPromptOptions struct {
	Placeholder, Tokens, Hint string
}

// SystemPrompt is an editor with a token count.
func SystemPrompt(label string, text *string, o SystemPromptOptions) ui.Element {
	c := ui.Current()
	if label == "" || text == nil {
		panic(fmt.Sprintf("agent: SystemPrompt %q needs a label and text", label))
	}
	def(&o.Placeholder, "You are a helpful assistant.")
	def(&o.Tokens, "≈ %d tokens")
	def(&o.Hint, "Sent before every message")
	t := c.Theme()
	textSig := ui.NewSignal(*text)
	ui.Watch(textSig.Get, func(_, _ string) { *text = textSig.Get() })
	root := ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Background(s.Palette.Background), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(label)
	var in ui.Element
	root.Children(func() {
		ui.DynamicOn(textSig.Get, func(string) {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.
				Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				tile("square-terminal", s.Palette.Accent, t.Space(7))
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(label).Style(s.FontWeight(s.Bold), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Hint).Style(s.FontSize(t.Rem(0.75)), s.SingleLine(true))
				})
				tokens := (utf8.RuneCountInString(textSig.Get()) + 3) / 4
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Tokens, tokens)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12))).ContentTransition(ui.ContentTransition{})
			})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in = ui.TextArea(textSig).Lines(4, 12).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.Padding(t.Space(3))).Label(label)
		})
	})
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(root.FocusWithin())) }, ui.Snappy).Get))
	in.OnChange(func() {
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("SystemPrompt", "edited", "runes", utf8.RuneCountInString(textSig.Get()))
	})
	return root
}
