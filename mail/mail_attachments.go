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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
			glyph("paperclip", 14)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(summary).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true))
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		cards := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)))
		cards.Children(func() {
			for i, a := range attachments {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(a.Name)
				mark, ink := fileLook(t, a.Name)
				// TODO(mygo 1.0): .Width(t.Space(54)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				box := ui.Row().Style(s.Width(t.Space(54)), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border), s.Background(s.Palette.
					Background))
				kit.Stagger(cards, box, i).Children(func() {
					tile(mark, ink)
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(a.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
