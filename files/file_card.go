package files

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

// FileAction identifies a chosen file menu action.
type FileAction uint8

// File menu actions.
const (
	FileActionNone FileAction = iota
	FileActionOpen
	FileActionRename
	FileActionDelete
)

// FileCardOptions word the menu and dates.
type FileCardOptions struct {
	Menu, Open, Rename, Delete string
	FormatDate                 func(t time.Time) string
}

// FileCard shows a preview band, details and menu; it lifts.
func FileCard(item FileItem, action *FileAction, o FileCardOptions) (root, menu ui.Element) {
	c := ui.Current()
	validFile("FileCard", item)
	if action == nil || *action > FileActionDelete {
		panic(fmt.Sprintf("files: FileCard %q needs a known bound action", item.Name))
	}
	def(&o.Menu, "File actions")
	def(&o.Open, "Open")
	def(&o.Rename, "Rename")
	def(&o.Delete, "Delete")
	if o.FormatDate == nil {
		o.FormatDate = shortDate
	}
	t := ui.Untrack(c.Theme)
	ink := kindInk(t, item)
	root = kit.Lift(kit.Card().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(item.Name))
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(t.Space(24)), s.Align(s.Center), s.Justify(s.Center), s.Background(ink.Alpha(0.08))).Children(func() {
			fileTile(item, t.Space(14))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(2), t.Space(2.5), t.Space(3))).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(item.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					sizeText(item.Size).Style(s.FontSize(t.Rem(0.75)))
					kit.Muted("·").Style(s.FontSize(t.Rem(0.75)))
					kit.Muted(o.FormatDate(item.Modified)).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				})
			})
			menu = kit.Press(ui.ButtonBase().Label(o.Menu).Tooltip(o.Menu).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
			menuHot := kit.Hover(menu)
			menu.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(menuHot.Get())) }, ui.Snappy).Get)).
				Children(func() { ui.Icon(icon.Must("ellipsis")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
			menu.Menu(func(m *ui.Menu) {
				for _, it := range []struct {
					name   string
					action FileAction
				}{{o.Open, FileActionOpen}, {o.Rename, FileActionRename}, {o.Delete, FileActionDelete}} {
					// 1.0 的项自己带 OnClick：谁被点谁干活，不再靠打开时回头问「谁被选中」。
					m.Item(it.name).OnClick(func() {
						*action = it.action
						root.SetChanged()
						sound.Play(sound.Tap)
						kit.Log("FileCard", "menu", "action", int(it.action))
					})
				}
			})
		})
	})
	return root, menu
}
