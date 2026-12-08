package mail

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Attachment is one attached file.
type Attachment struct {
	Name string
	Size int64
}

// MailAttachmentsOptions word the summary line.
type MailAttachmentsOptions struct{ One, Many string }

// MailAttachments shows attachment cards with sizes.
func MailAttachments(attachments []Attachment, o MailAttachmentsOptions) ui.Element {
	c := ui.Current()
	if len(attachments) == 0 {
		panic("mail: MailAttachments needs attachments")
	}
	def(&o.One, "1 attachment · %s")
	def(&o.Many, "%d attachments · %s")
	total := int64(0)
	names := make([]string, len(attachments))
	for i, a := range attachments {
		names[i] = a.Name
		if a.Name == "" || a.Size < 0 || total > math.MaxInt64-a.Size {
			panic(fmt.Sprintf("mail: MailAttachments has an invalid file %q", a.Name))
		}
		total += a.Size
	}
	unique("MailAttachments", names)
	summary := fmt.Sprintf(o.One, bytes(total))
	if len(attachments) > 1 {
		summary = fmt.Sprintf(o.Many, len(attachments), bytes(total))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
			glyph("paperclip", 14)
			ui.Text(summary).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true))
		})
		cards := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)))
		cards.Children(func() {
			for i, a := range attachments {
				mark, ink := fileLook(t, a.Name)
				box := ui.Row().Style(s.Width(t.Space(54)), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border), s.Background(s.Palette.
					Background)).Key(a.Name)

				kit.Stagger(cards, box, i).Children(func() {
					tile(mark, ink)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(a.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						kit.Muted(bytes(a.Size)).Style(s.FontSize(t.Rem(0.7)))
					})
				})
			}
		})
	})
	return root
}

// fileLook picks an icon and ink from a file's extension.
func fileLook(t *ui.Theme, name string) (string, s.Color) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".pdf", ".doc", ".docx", ".txt", ".md":
		return "file-text", t.Danger
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg":
		return "file-image", t.Accent
	case ".zip", ".tar", ".gz", ".7z":
		return "file-archive", t.Warning
	case ".csv", ".xlsx", ".xls", ".numbers":
		return "file-spreadsheet", t.Success
	}
	return "file", t.TextMuted
}
