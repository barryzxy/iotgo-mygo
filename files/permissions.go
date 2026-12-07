package files

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PermissionRole is a file access level.
type PermissionRole uint8

// Access levels.
const (
	Viewer PermissionRole = iota
	Editor
	Owner
)

// PermissionsOptions name the roles and say what each may do.
type PermissionsOptions struct {
	Viewer, Editor, Owner             string
	ViewerNote, EditorNote, OwnerNote string
}

// Permissions picks owner, editor or viewer; cue Select.
func Permissions(label string, role *PermissionRole, o PermissionsOptions) ui.Element {
	c := ui.Current()
	if label == "" || role == nil || *role > Owner {
		panic(fmt.Sprintf("files: Permissions %q needs a label and a known role", label))
	}
	def(&o.Viewer, "Viewer")
	def(&o.Editor, "Editor")
	def(&o.Owner, "Owner")
	def(&o.ViewerNote, "Can view and comment")
	def(&o.EditorNote, "Can edit and share")
	def(&o.OwnerNote, "Full control, including deleting")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).FocusGroup(ui.Vertical).Role(ui.RoleRadioGroup).Label(label)
	root.Children(func() {
		for i, it := range []struct {
			role              PermissionRole
			name, note, glyph string
		}{{Owner, o.Owner, o.OwnerNote, "crown"}, {Editor, o.Editor, o.EditorNote, "pencil"}, {Viewer, o.Viewer, o.ViewerNote, "eye"}} {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(it.role)
			on := *role == it.role
			// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := kit.Press(ui.ButtonBase().Label(it.name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius)).Checked(on).Role(ui.RoleRadio))
			kit.Stagger(root, row, i)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(row.Hovered())).Mix(s.Palette.Accent.Alpha(0.08), unit(on))
			}, ui.Snappy).Get))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			row.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
			row.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
					ink := t.TextMuted.Mix(t.Accent, unit(on))
					// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(ink.Alpha(0.12)), s.TextColor(ink)).
						Children(func() { ui.Icon(icon.Must(it.glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(it.name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(it.note).Style(s.FontSize(t.Rem(0.8)), s.Wrap(true))
					})
					ring := ui.Box().Style(s.Width(t.Space(4.5)), s.Height(t.Space(4.5))).Style(s.NoShrink(true), s.Radius(999))
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					ring.Style(s.BorderWidth(t.Space(0.5)), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					dot := ring.AnimateTo("dot", unit(on), ui.Bouncy)
					ring.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
						d := r.W * 0.5 * dot
						p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, s.Palette.Accent, 999)
					}))
				})
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			row.OnClick(func() {
				if !on {
					*role = it.role
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Permissions", "selected", "role", int(*role))
				}
			})
		}
	})
	return root
}
