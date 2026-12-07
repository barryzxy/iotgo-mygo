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
	t := c.Theme()
	ink := kindInk(t, item)
	root = kit.Lift(kit.Card().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(item.Name))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(ink.Alpha(0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Height(t.Space(24)), s.Align(s.Center), s.Justify(s.Center), s.Background(ink.Alpha(0.08))).Children(func() {
			fileTile(item, t.Space(14))
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(2), t.Space(2.5), t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(item.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					sizeText(item.Size).Style(s.FontSize(t.Rem(0.75)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted("·").Style(s.FontSize(t.Rem(0.75)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.FormatDate(item.Modified)).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				})
			})
			menu = kit.Press(ui.ButtonBase().Label(o.Menu).Tooltip(o.Menu).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
			menu.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(menu.Hovered())) }, ui.Snappy).Get)).
				Children(func() { ui.Icon(icon.Must("ellipsis")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
			menu.Menu(func(m *ui.Menu) {
				for _, it := range []struct {
					name   string
					action FileAction
				}{{o.Open, FileActionOpen}, {o.Rename, FileActionRename}, {o.Delete, FileActionDelete}} {
					if m.Item(it.name).Chosen() {
						*action = it.action
						root.SetChanged()
						sound.Play(sound.Tap)
						kit.Log("FileCard", "menu", "action", int(it.action))
					}
				}
			})
		})
	})
	return root, menu
}
