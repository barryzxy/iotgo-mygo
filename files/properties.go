package files

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PropertiesOptions name the fields; Bytes words the exact size.
type PropertiesOptions struct {
	Size, Type, Modified, Created, Path, Bytes string
	FormatDate                                 func(t time.Time) string
}

// Properties shows a file's size, type, dates and path.
func Properties(item FileItem, path, kind string, created time.Time, o PropertiesOptions) ui.Element {
	c := ui.Current()
	validFile("Properties", item)
	if path == "" || kind == "" || created.IsZero() {
		panic(fmt.Sprintf("files: Properties %q needs a path, a type and a creation time", item.Name))
	}
	def(&o.Size, "Size")
	def(&o.Type, "Type")
	def(&o.Modified, "Modified")
	def(&o.Created, "Created")
	def(&o.Path, "Path")
	def(&o.Bytes, "%d bytes")
	if o.FormatDate == nil {
		o.FormatDate = func(t time.Time) string { return t.Format("Jan 2, 2006 at 15:04") }
	}
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(item.Name)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			fileTile(item, t.Space(11))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(item.Name).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				kit.Muted(kind).Style(s.FontSize(t.Rem(0.8)))
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			field := func(i int, name string, value func()) {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
					kit.Muted(name).Style(s.FontSize(t.Rem(0.8)), s.Width(t.Space(20)), s.NoShrink(true))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(value)
				}).Key(i)
			}
			field(0, o.Size, func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					sizeText(item.Size).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.Text))
					kit.Muted(fmt.Sprintf(o.Bytes, item.Size)).Style(s.FontSize(t.Rem(0.75)))
				})
			})
			field(1, o.Type, func() {
				ui.Text(kind).Style(s.FontSize(t.Rem(0.85)))
			})
			field(2, o.Modified, func() {
				ui.Text(o.FormatDate(item.Modified)).Style(s.FontSize(t.Rem(0.85)))
			})
			field(3, o.Created, func() {
				ui.Text(o.FormatDate(created)).Style(s.FontSize(t.Rem(0.85)))
			})
			field(4, o.Path, func() {
				ui.Text(path).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)))
			})
		})
	})
	return root
}
