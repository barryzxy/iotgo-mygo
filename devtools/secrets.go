package devtools

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Secret is one stored secret; Updated is optional.
type Secret struct{ Name, Value, Updated string }

// SecretsOptions word the panel; Reveal and Hide take the name.
type SecretsOptions struct{ Title, Reveal, Hide, Empty string }

// mask hides a secret without telling its length.
const mask = "••••••••••••"

// Secrets lists masked secrets; reveal reports a change; cue Toggle.
func Secrets(secrets []Secret, o SecretsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Secrets")
	names := make([]string, len(secrets))
	for i, s := range secrets {
		if s.Value == "" {
			panic(fmt.Sprintf("devtools: Secrets %q needs a value", s.Name))
		}
		names[i] = s.Name
	}
	if len(secrets) > 0 {
		unique("Secrets", names)
	}
	def(&o.Reveal, "Reveal %s")
	def(&o.Hide, "Hide %s")
	def(&o.Empty, "No secrets")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	shown := ui.Local(root, "shown", func() map[string]bool { return map[string]bool{} })
	root.Children(func() {
		kit.CardHead("lock", o.Title, func() { kit.Chip(fmt.Sprint(len(secrets)), style.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.5)), style.Padding(t.Space(1.5)))
		list.Children(func() {
			if len(secrets) == 0 {
				empty("lock", o.Empty)
			}
			for i, s := range secrets {
				open := (*shown)[s.Name]
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(s.Name)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(t.Space(2)), style.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					ink, mark := style.Palette.TextMuted, "lock"
					if open {
						ink, mark = style.Palette.Warning, "lock-open"
					}
					c.Key(open)
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(tile(mark, ink, t.Space(8)), style.Transform{Scale: 0.8}, 0)
					// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.75))).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .MaxWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(s.Name).Style(style.Font("monospace"), style.FontSize(t.Rem(0.78)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(t.Space(40)), style.SingleLine(true))
							if s.Updated != "" {
								dot()
								// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(s.Updated).Style(style.FontSize(t.Rem(0.68)), style.MinWidth(0), style.SingleLine(true))
							}
						})
						value := mask
						if open {
							value = s.Value
						}
						c.Key(open)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						v := ui.Text(value).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(v, style.Transform{X: -t.Space(1)}, 0)
						if !open {
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							v.TextColor(style.Palette.TextMuted)
						}
					})
					label := fmt.Sprintf(o.Reveal, s.Name)
					if open {
						label = fmt.Sprintf(o.Hide, s.Name)
					}
					b := kit.Press(ui.ButtonBase().Label(label).Size(t.Space(8), t.Space(8)).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.NoShrink(true)).Checked(open))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(style.Palette.Warning.Alpha(0.15), unit(open)), ui.Snappy))
					b.Children(func() {
						eye := "eye"
						if open {
							eye = "eye-off"
						}
						glyph(eye, 16).Style(style.TextColor(style.Palette.TextMuted))
					})
					// TODO(mygo 1.0): this handler changes (*shown)[s.Name], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						(*shown)[s.Name] = !open
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("Secrets", "revealed", "index", i, "shown", !open)
					})
				})
			}
		})
	})
	return root
}
