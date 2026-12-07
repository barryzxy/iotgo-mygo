package agent

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Command is one entry of SlashCommands.
type Command struct {
	Name, Description, Icon string
}

// SlashCommandsOptions word the empty list.
type SlashCommandsOptions struct {
	Empty string
}

// SlashCommands lists the commands matching a "/" prompt.
func SlashCommands(label string, commands []Command, query *string, chosen *string, o SlashCommandsOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(commands) == 0 || query == nil || chosen == nil {
		panic(fmt.Sprintf("agent: SlashCommands %q needs a label, commands and a choice", label))
	}
	seen := map[string]bool{}
	for _, cmd := range commands {
		if len(cmd.Name) < 2 || cmd.Name[0] != '/' || cmd.Icon == "" || seen[cmd.Name] {
			panic(fmt.Sprintf("agent: SlashCommands %q commands need unique /names and icons", label))
		}
		seen[cmd.Name] = true
	}
	def(&o.Empty, "No matching commands")
	t := c.Theme()
	gen := listGen()
	onFrame(func() string { return *query }, func(_, _ string) { bumpList(gen) })
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.12)})).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		ui.DynamicOn(gen.Get, func(int) {
			q := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(*query), "/"))
			n := 0
			for _, cmd := range commands {
				if !strings.HasPrefix(strings.ToLower(cmd.Name[1:]), q) {
					continue
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				on := cmd.Name == *chosen
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(cmd.Name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on))
				bHot := wireHover(b)
				kit.Arrive(b, s.Transform{Y: t.Space(1)}, time.Duration(n)*25*time.Millisecond)
				n++
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				bg := s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
				if on {
					bg = s.Palette.Accent.Alpha(0.12)
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Children(func() {
					tile(cmd.Icon, s.Palette.Accent, t.Space(7))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(cmd.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.SingleLine(true))
						if cmd.Description != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(cmd.Description).Style(s.FontSize(t.Rem(0.8)), s.MinWidth(0), s.SingleLine(true))
						}
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				name := cmd.Name
				b.OnClick(func() {
					if *chosen != name {
						*chosen = name
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("SlashCommands", "selected")
					}
				})
			}
			if n == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(3))).Children(func() {
					ui.Icon(icon.Must("search-x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
					kit.Muted(o.Empty)
				})
			}
		})
	})
}
