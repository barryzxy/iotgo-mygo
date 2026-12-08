package form

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Bug is what a BugReport edits; Severity is a choice.
type Bug struct{ Title, Steps, Severity, Attachment string }

// BugReportOptions tune a BugReport.
type BugReportOptions struct {
	// Labels and button copy; Attach tunes the file field.
	Title, Steps, Severity, Attachment, Send string
	Attach                                   FileFieldOptions
}

// BugReport takes title, steps, severity and an attached file.
func BugReport(value *Bug, severities []string, o BugReportOptions) (root, send, attach ui.Element) {
	c := ui.Current()
	if value == nil || len(severities) == 0 {
		panic("form: BugReport needs a value and severities")
	}
	def(&o.Title, "Title")
	def(&o.Steps, "Steps to reproduce")
	def(&o.Severity, "Severity")
	def(&o.Attachment, "Attachment")
	def(&o.Send, "Send report")
	t := c.Theme()
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	root.Children(func() {
		FieldGroup(o.Title, FieldGroupOptions{}, func() {
			edited(root, ui.TextInput(&value.Title).Style(s.Width(s.Fill)))
		})
		FieldGroup(o.Steps, FieldGroupOptions{}, func() {
			edited(root, ui.TextArea(&value.Steps).Lines(4, 8).Style(s.Width(s.Fill)))
		})
		FieldGroup(o.Severity, FieldGroupOptions{}, func() {
			edited(root, choice.Dropdown(o.Severity, severities, &value.Severity))
		})
		var file ui.Element
		file, attach = FileField(o.Attachment, &value.Attachment, o.Attach)
		edited(root, file)
		send = primary(o.Send).Disabled(blank(value.Title) || blank(value.Steps))
	})
	kit.Click(send, sound.Send, func() {
		kit.Log("BugReport", "send", "steps", len(value.Steps), "attached", value.Attachment != "")
	})
	return root, send, attach
}
