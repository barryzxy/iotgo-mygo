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
	t := ui.Untrack(c.Theme)
	dimension("FilePreview", &o.Height, t.Space(56))
	typeName := o.Folder
	if !item.Dir {
		typeName = fmt.Sprintf(o.FileType, strings.ToUpper(strings.TrimPrefix(filepath.Ext(item.Name), ".")))
	}
	root := kit.Card().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(label)
	kit.Arrive(root, s.Transform{Scale: 0.98}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			fileTile(item, t.Space(8))
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(item.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					kit.Muted(typeName).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					if !item.Dir {
						kit.Muted("·").Style(s.FontSize(t.Rem(0.75)))
						sizeText(item.Size).Style(s.FontSize(t.Rem(0.75)))
					}
				})
			})
		})
		body := ui.Column().Style(s.Width(s.Fill), s.Height(o.Height), s.Background(s.Palette.Surface), s.Overflow(s.Clip))
		body.Children(func() {
			switch {
			case kind == "image":
				ui.Image(img).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
			case kind == "file-text" || kind == "file-code":
				if content == "" {
					kit.Muted(o.Empty).Style(s.Padding(t.Space(3)))
					return
				}
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(t.Space(2), 0)).Children(func() { previewLines(content) })
			default:
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					fileTile(item, t.Space(16))
					ui.Text(item.Name).Style(s.FontWeight(s.Bold))
					kit.Muted(typeName).Style(s.FontSize(t.Rem(0.8)))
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
	t := ui.Untrack(c.Theme)
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	digits := float32(len(strconv.Itoa(len(lines))))
	for i, line := range lines {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(0, t.Space(3))).Children(func() {
			kit.Numeric(strconv.Itoa(i+1)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted.Alpha(0.7)), s.Width(t.Space(2*digits)), s.NoShrink(true), s.TextAlign(s.End))
			ui.Text(strings.ReplaceAll(line, "\t", "    ")).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.LineHeight(1.6), s.Grow(1), s.MinWidth(0))
		}).Key(i)
	}
}
