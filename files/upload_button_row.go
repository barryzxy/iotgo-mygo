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
	t := ui.Untrack(c.Theme)
	root = ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(o.Upload + " · " + o.New)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		upload = kit.Press(ui.ButtonBase().Label(o.Upload).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius)))
		uploadHot := kit.Hover(upload)
		upload.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(uploadHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
		upload.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				// 悬停把图标抬起半格：Translate 只吃定值，所以整条属性随补间重算。
				lift := ui.AnimateTo(func() float32 { return unit(uploadHot.Get()) }, ui.Snappy)
				ui.Icon(icon.Must("upload")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.Dynamic(func() s.Attr { return s.Translate(0, -t.Space(0.5)*lift.Get()) }))
				ui.Text(o.Upload).Style(s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		upload.OnClick(func() {
			*action = UploadFiles
			root.SetChanged()
			sound.Play(sound.Open)
			kit.Log("UploadButtonRow", "upload")
		})
		newMenu = kit.Press(ui.ButtonBase().Label(o.New).Style(s.Padding(t.Space(1.5), t.Space(2.5), t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
		newHot := kit.Hover(newMenu)
		newMenu.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(newHot.Get())) }, ui.Snappy).Get))
		newMenu.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Icon(icon.Must("plus")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(o.New).Style(s.FontWeight(s.Bold), s.NoShrink(true))
				ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
			})
		})
		// 菜单项没有「问谁被选中」的入口，逐项挂 OnClick 才是 1.0 的形状。
		newMenu.Menu(func(m *ui.Menu) {
			for _, it := range []struct {
				name   string
				action UploadAction
			}{{o.Folder, UploadNewFolder}, {o.File, UploadNewFile}} {
				it := it
				m.Item(it.name).OnClick(func() {
					*action = it.action
					root.SetChanged()
					sound.Play(sound.Open)
					kit.Log("UploadButtonRow", "new", "action", int(it.action))
				})
			}
		})
	})
	return root, upload, newMenu
}
