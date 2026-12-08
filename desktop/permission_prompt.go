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
	def(&o.Icon, "shield")
	def(&o.Title, "%s would like to access your %s")
	def(&o.Allow, "Allow")
	def(&o.Deny, "Don't allow")
	def(&o.Allowed, "Access allowed. Change it in Settings.")
	def(&o.Denied, "Access denied. Change it in Settings.")
	if strings.TrimSpace(app) == "" || strings.TrimSpace(resource) == "" || access == nil || *access < Undecided || *access > Denied {
		panic(fmt.Sprintf("desktop: PermissionPrompt %q needs a resource and a known answer", app))
	}
	t := theme()
	// 答案两头都写：这里点下，或 app 从外面定下来，按钮和脚注都跟着变。
	cur := host(access)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(5)), s.Align(s.Center)).Role(ui.RoleAlertDialog).Label(fmt.Sprintf(o.Title, app, resource))
	return root.Children(func() {
		kit.Arrive(tile(o.Icon, t.Accent, t.Space(12)).Style(s.Radius(999)), s.Transform{Scale: 0.6}, 0)
		ui.Textf(o.Title, app, resource).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center))
		if o.Text != "" {
			kit.Muted(o.Text).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
		}
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2))).Children(func() {
			for _, a := range [2]Access{Denied, Allowed} {
				label := o.Deny
				if a == Allowed {
					label = o.Allow
				}
				on := func() bool { return cur.Get() == a }
				b := kit.Press(ui.ButtonBase().Label(label).Checked(on).Style(s.Grow(1), s.Basis(t.Space(30)), s.Padding(t.Space(2), t.Space(3)), s.Radius(999)))
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					hot := unit(bHot.Get())
					if on() && a == Allowed {
						return t.Accent.Mix(t.Text, 0.12*hot)
					}
					return t.Background.Mix(t.SurfaceHover, hot)
				}, ui.Snappy).Get)).Style(s.BorderWidth(2), s.BorderColor(ui.AnimateColorTo(func() s.Color {
					return t.Border.Mix(t.Accent, unit(on() && a == Denied)).Mix(t.Text.Alpha(0.3), unit(on() && a == Allowed))
				}, ui.Snappy).Get))
				fg := t.Text
				if a == Allowed {
					fg = t.AccentText
				}
				b.Children(func() {
					ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(fg), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
				})
				b.OnClick(func() {
					if !on() {
						cur.Set(a)
						root.SetChanged()
						sound.Play(sound.Tap)
						kit.Log("PermissionPrompt", "answered", "allowed", a == Allowed)
					}
				})
			}
		}).Key("answers")
		// 脚注跟着答案走：定下来之后换个说法，来回改时整块重画，不留上一个答案的残影。
		ui.Dynamic(func() {
			switch cur.Get() {
			case Undecided:
				return
			}
			note, mark, ink := o.Allowed, "circle-check", t.Success
			if cur.Get() == Denied {
				note, mark, ink = o.Denied, "circle-x", t.Danger
			}
			kit.Arrive(ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)), s.Transform{Y: t.Space(1)}, 0).Children(func() {
				glyph(mark, 14).Style(s.TextColor(ink))
				kit.Muted(note).Style(s.FontSize(t.Rem(0.76)), s.Grow(1), s.MinWidth(0), s.Wrap(true))
			}).Key(int(cur.Get()))
		})
	})
}
