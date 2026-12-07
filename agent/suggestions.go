package agent

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Suggestion is one prompt chip.
type Suggestion struct {
	Text, Icon string
}

// Suggestions are prompt chips; a tap fills the box.
func Suggestions(label string, prompts []Suggestion, draft *string) ui.Element {
	c := ui.Current()
	if label == "" || len(prompts) == 0 || draft == nil {
		panic(fmt.Sprintf("agent: Suggestions %q needs a label, prompts and a draft", label))
	}
	seen := map[string]bool{}
	for _, p := range prompts {
		if p.Text == "" || p.Icon == "" || seen[p.Text] {
			panic(fmt.Sprintf("agent: Suggestions %q prompts need unique text and an icon", label))
		}
		seen[p.Text] = true
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		for i, p := range prompts {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(p.Text)
			on := *draft == p.Text
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(p.Text).
				Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.MaxWidth(s.Percent(100))).Checked(on))
			kit.Lift(b)
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on || b.Hovered())) }, ui.Snappy).Get))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.Accent.Alpha(0.08), unit(on)) }, ui.Snappy).Get))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(b, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond)
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Must(p.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(p.Text).Style(s.FontSize(t.Rem(0.9)), s.NoShrink(true), s.MaxWidth(t.Space(44)))
				})
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			b.OnClick(func() {
				if !on {
					*draft = p.Text
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("Suggestions", "filled", "index", i)
				}
			})
		}
	})
}
