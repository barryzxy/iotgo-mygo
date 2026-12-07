package files

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilePreviewOptions size the preview and word its parts.
type FilePreviewOptions struct {
	Height float32
	// FileType words a type, "%s" taking the extension.
	Empty, FileType, Folder, Modified string
	FormatDate                        func(t time.Time) string
}

// FilePreview shows text, an image or details by file type.
func FilePreview(label string, item FileItem, content string, img *ui.Bitmap, o FilePreviewOptions) ui.Element {
	c := ui.Current()
	validFile("FilePreview", item)
	if label == "" {
		panic("files: FilePreview needs a label")
	}
	kind := itemGlyph(item)
	if kind == "image" && img == nil {
		panic(fmt.Sprintf("files: FilePreview %q needs image data for %q", label, item.Name))
	}
	def(&o.Empty, "Empty file")
	def(&o.FileType, "%s file")
	def(&o.Folder, "Folder")
	def(&o.Modified, "Modified")
	if o.FormatDate == nil {
		o.FormatDate = shortDate
	}
	t := c.Theme()
	dimension("FilePreview", &o.Height, t.Space(56))
	typeName := o.Folder
	if !item.Dir {
		typeName = fmt.Sprintf(o.FileType, strings.ToUpper(strings.TrimPrefix(filepath.Ext(item.Name), ".")))
	}
	root := kit.Card().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.98}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			fileTile(item, t.Space(8))
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(item.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(typeName).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					if !item.Dir {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted("·").Style(s.FontSize(t.Rem(0.75)))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						sizeText(item.Size).Style(s.FontSize(t.Rem(0.75)))
					}
				})
			})
		})
		// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body := ui.Column().Style(s.Width(s.Fill), s.Height(o.Height), s.Background(s.Palette.Surface), s.Overflow(s.Clip))
		body.Children(func() {
			// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			switch {
			case kind == "image":
				ui.Image(img).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
			case kind == "file-text" || kind == "file-code":
				if content == "" {
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Empty).Style(s.Padding(t.Space(3)))
					return
				}
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(t.Space(2), 0)).Children(func() { previewLines(content) })
			default:
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					fileTile(item, t.Space(16))
					ui.Text(item.Name).Style(s.FontWeight(s.Bold))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(typeName).Style(s.FontSize(t.Rem(0.8)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Modified + " " + o.FormatDate(item.Modified)).Style(s.FontSize(t.Rem(0.8)))
				})
			}
		})
	})
	return root
}

// previewLines shows text lines numbered in a quiet gutter.
func previewLines(content string) {
	c := ui.Current()
	t := c.Theme()
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	digits := float32(len(strconv.Itoa(len(lines))))
	for i, line := range lines {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(i)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(0, t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(s.Palette.TextMuted.Alpha(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Width(t.Space(2 * digits)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(strconv.Itoa(i+1)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted.Alpha(0.7)), s.Width(t.Space(2*digits)), s.NoShrink(true), s.TextAlign(s.End))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(strings.ReplaceAll(line, "\t", "    ")).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.LineHeight(1.6), s.Grow(1), s.MinWidth(0))
		})
	}
}
