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
	// 角色是宿主的枚举指针，镜像成信号：选中态、边框和圆点都读它。
	sel := ptrValue(role, "permission role")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).FocusGroup(ui.Vertical).Role(ui.RoleRadioGroup).Label(label)
	root.Children(func() {
		for i, it := range []struct {
			role              PermissionRole
			name, note, glyph string
		}{{Owner, o.Owner, o.OwnerNote, "crown"}, {Editor, o.Editor, o.EditorNote, "pencil"}, {Viewer, o.Viewer, o.ViewerNote, "eye"}} {
			i, it := i, it
			on := func() bool { return sel.Get() == it.role }
			row := kit.Press(ui.ButtonBase().Label(it.name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius)).Checked(on).Role(ui.RoleRadio)).Key(it.role)
			rowHot := kit.Hover(row)

			kit.Stagger(root, row, i)
			row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get())).Mix(s.Palette.Accent.Alpha(0.08), unit(on()))
			}, ui.Snappy).Get))
			row.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
			row.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
					ink := ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(on())) }, ui.Snappy)
					ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(func() s.Color { return ink.Get().Alpha(0.12) }), s.TextColor(ink.Get)).
						Children(func() { ui.Icon(icon.Must(it.glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(it.name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)))
						kit.Muted(it.note).Style(s.FontSize(t.Rem(0.8)), s.Wrap(true))
					})
					ring := ui.Box().Style(s.Width(t.Space(4.5)), s.Height(t.Space(4.5))).Style(s.NoShrink(true), s.Radius(999))
					ring.Style(s.BorderWidth(t.Space(0.5)), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
					dot := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
					// Draw 里只读 Peek：补间自己索帧，绘制里 Get 会把样式绑定订阅进绘制。
					ring.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
						d := r.W * 0.5 * dot.Peek()
						p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, s.Palette.Accent, 999)
					}))
				})
			})
			row.OnClick(func() {
				if !on() {
					sel.Set(it.role)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Permissions", "selected", "role", int(it.role))
				}
			})
		}
	})
	return root
}
