package files

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UploadAction is an upload or creation action.
type UploadAction uint8

// Upload row actions.
const (
	UploadNone UploadAction = iota
	UploadFiles
	UploadNewFolder
	UploadNewFile
)

// UploadButtonRowOptions word the buttons and menu.
type UploadButtonRowOptions struct {
	Upload, New, Folder, File string
}

// UploadButtonRow is Upload and a New menu; cue Open.
func UploadButtonRow(action *UploadAction, o UploadButtonRowOptions) (root, upload, newMenu ui.Element) {
	c := ui.Current()
	if action == nil || *action > UploadNewFile {
		panic("files: UploadButtonRow needs a known bound action")
	}
	def(&o.Upload, "Upload")
	def(&o.New, "New")
	def(&o.Folder, "New folder")
	def(&o.File, "New file")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(o.Upload + " · " + o.New)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		upload = kit.Press(ui.ButtonBase().Label(o.Upload).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius)))
		upload.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(upload.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
		upload.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				lift := upload.AnimateTo("lift", unit(upload.Hovered()), ui.Snappy)
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				ui.Icon(icon.Must("upload")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.Translate(0, -t.Space(0.5)*lift))
				ui.Text(o.Upload).Style(s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		upload.OnClick(func() {
			*action = UploadFiles
			root.SetChanged()
			sound.Play(sound.Open)
			kit.Log("UploadButtonRow", "upload")
		})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		newMenu = kit.Press(ui.ButtonBase().Label(o.New).Style(s.Padding(t.Space(1.5), t.Space(2.5), t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
		newMenu.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(newMenu.Hovered())) }, ui.Snappy).Get))
		newMenu.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Icon(icon.Must("plus")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(o.New).Style(s.FontWeight(s.Bold), s.NoShrink(true))
				ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
			})
		})
		newMenu.Menu(func(m *ui.Menu) {
			for _, it := range []struct {
				name   string
				action UploadAction
			}{{o.Folder, UploadNewFolder}, {o.File, UploadNewFile}} {
				if m.Item(it.name).Chosen() {
					*action = it.action
					root.SetChanged()
					sound.Play(sound.Open)
					kit.Log("UploadButtonRow", "new", "action", int(it.action))
				}
			}
		})
	})
	return root, upload, newMenu
}
