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

// Capability is one thing an agent can do.
type Capability struct {
	Icon, Title, Text string
}

// AgentWelcomeOptions word the subtitle.
type AgentWelcomeOptions struct {
	Subtitle string
}

// AgentWelcome greets with starter prompts and capabilities; rises in.
func AgentWelcome(greeting string, prompts []Suggestion, capabilities []Capability, chosen *int, o AgentWelcomeOptions) ui.Element {
	c := ui.Current()
	if greeting == "" || len(prompts) == 0 || chosen == nil || *chosen < -1 || *chosen >= len(prompts) {
		panic(fmt.Sprintf("agent: AgentWelcome %q needs a greeting, prompts and a choice or -1", greeting))
	}
	seen := map[string]bool{}
	for _, p := range prompts {
		if p.Text == "" || p.Icon == "" || seen[p.Text] {
			panic(fmt.Sprintf("agent: AgentWelcome %q prompts need unique text and an icon", greeting))
		}
		seen[p.Text] = true
	}
	titles := map[string]bool{}
	for _, k := range capabilities {
		if k.Icon == "" || k.Title == "" || titles[k.Title] {
			panic(fmt.Sprintf("agent: AgentWelcome %q capabilities need unique titles and icons", greeting))
		}
		titles[k.Title] = true
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(5)), s.Align(s.Center), s.Padding(t.Space(6), t.Space(4))).Role(ui.RoleGroup).Label(greeting)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(4)}, 0)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			orb := ui.Box().Size(t.Space(14), t.Space(14)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(orb, s.Transform{Scale: 0.6}, 80*time.Millisecond).Children(func() {
				ui.Icon(icon.Must("sparkles")).Size(t.Space(7), t.Space(7))
			})
			// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(greeting).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.4)), s.Align(s.Center), s.Justify(s.Center))
			if o.Subtitle != "" {
				kit.Muted(o.Subtitle).Style(s.Align(s.Center), s.Justify(s.Center), s.Wrap(true))
			}
		})
		if len(capabilities) > 0 {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Columns(s.Repeat(len(capabilities), s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				for i, k := range capabilities {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(k.Title)
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					card := ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(1)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Surface))
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(card, s.Transform{Y: t.Space(2)}, 150*time.Millisecond+time.Duration(i)*60*time.Millisecond)
					card.Children(func() {
						tile(k.Icon, s.Palette.Accent, t.Space(7))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(k.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)))
						if k.Text != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(k.Text).Style(s.FontSize(t.Rem(0.8)), s.Wrap(true))
						}
					})
				}
			})
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Justify(s.Center)).FocusGroup(ui.Horizontal).Children(func() {
			for i, p := range prompts {
				c.Key(p.Text)
				on := i == *chosen
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(p.Text).Style(s.MaxWidth(s.Percent(100)), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)).Checked(on))
				kit.Lift(b)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(b, s.Transform{Y: t.Space(2)}, 300*time.Millisecond+time.Duration(i)*50*time.Millisecond)
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Border(1, b.AnimateColor("ring", t.Border.Mix(t.Accent, unit(on || b.Hovered())), ui.Snappy))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				b.Background(b.AnimateColor("bg", t.Background.Mix(s.Palette.Accent.Alpha(0.08), unit(on)), ui.Snappy))
				b.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must(p.Icon)).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.Accent))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(p.Text).Style(s.FontSize(t.Rem(0.9)), s.NoShrink(true), s.MaxWidth(t.Space(44)))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*chosen = i
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("AgentWelcome", "picked", "index", i)
				}
			}
		})
	})
}
