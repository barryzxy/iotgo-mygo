package desktop

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Access is a permission answer.
type Access int

// Answers.
const (
	Undecided Access = iota
	Allowed
	Denied
)

// PermissionPromptOptions word the prompt; Title formats app and resource.
type PermissionPromptOptions struct{ Icon, Title, Text, Allow, Deny, Allowed, Denied string }

// PermissionPrompt asks to allow access; cue Tap.
func PermissionPrompt(app, resource string, access *Access, o PermissionPromptOptions) ui.Element {
	c := ui.Current()
	def(&o.Icon, "shield")
	def(&o.Title, "%s would like to access your %s")
	def(&o.Allow, "Allow")
	def(&o.Deny, "Don't allow")
	def(&o.Allowed, "Access allowed. Change it in Settings.")
	def(&o.Denied, "Access denied. Change it in Settings.")
	if strings.TrimSpace(app) == "" || strings.TrimSpace(resource) == "" || access == nil || *access < Undecided || *access > Denied {
		panic(fmt.Sprintf("desktop: PermissionPrompt %q needs a resource and a known answer", app))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(5)), s.Align(s.Center)).Role(ui.RoleAlertDialog).Label(fmt.Sprintf(o.Title, app, resource))
	return root.Children(func() {
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(tile(o.Icon, s.Palette.Accent, t.Space(12)).Style(s.Radius(999)), s.Transform{Scale: 0.6}, 0)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf(o.Title, app, resource).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center))
		if o.Text != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Text).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("answers")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2))).Children(func() {
			for _, a := range [2]Access{Denied, Allowed} {
				label := o.Deny
				if a == Allowed {
					label = o.Allow
				}
				on := *access == a
				// TODO(mygo 1.0): .Basis(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(label).Checked(on).Style(s.Grow(1), s.Basis(t.Space(30)), s.Padding(t.Space(2), t.Space(3)), s.Radius(999)))
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				bg := t.Background.Mix(t.SurfaceHover, unit(b.Hovered()))
				if a == Allowed {
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					bg = t.Accent.Mix(t.Text, 0.12*unit(b.Hovered()))
				}
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				b.Background(b.AnimateColor("bg", bg, ui.Snappy)).Border(2, b.AnimateColor("ring", t.Border.Mix(t.Accent, unit(on && a == Denied)).Mix(s.Palette.Text.Alpha(0.3), unit(on && a == Allowed)), ui.Snappy))
				fg := s.Palette.Text
				if a == Allowed {
					fg = s.Palette.AccentText
				}
				b.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(fg), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*access = a
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("PermissionPrompt", "answered", "allowed", a == Allowed)
				}
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *access != Undecided {
			note, mark, ink := o.Allowed, "circle-check", s.Palette.Success
			if *access == Denied {
				note, mark, ink = o.Denied, "circle-x", s.Palette.Danger
			}
			c.Key(int(*access))
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)), s.Transform{Y: t.Space(1)}, 0).Children(func() {
				glyph(mark, 14).Style(s.TextColor(ink))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(note).Style(s.FontSize(t.Rem(0.76)), s.Grow(1), s.MinWidth(0), s.Wrap(true))
			})
		}
	})
}
