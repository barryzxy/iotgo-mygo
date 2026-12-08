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
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	// 标题与步骤写信号，发送钮读信号：两项都填上它才亮。
	title, steps := ptrString(&value.Title), ptrString(&value.Steps)
	root.Children(func() {
		FieldGroup(o.Title, FieldGroupOptions{}, func() {
			ui.TextInput(title).Style(s.Width(s.Fill))
		})
		FieldGroup(o.Steps, FieldGroupOptions{}, func() {
			ui.TextArea(steps).Lines(4, 8).Style(s.Width(s.Fill))
		})
		FieldGroup(o.Severity, FieldGroupOptions{}, func() {
			choice.Dropdown(o.Severity, severities, &value.Severity)
		})
		var file ui.Element
		file, attach = FileField(o.Attachment, &value.Attachment, o.Attach)
		_ = file
		send = primary(o.Send).Disabled(func() bool { return blank(title.Get()) || blank(steps.Get()) })
	})
	kit.Click(send, sound.Send, func() {
		kit.Log("BugReport", "send", "steps", len(value.Steps), "attached", value.Attachment != "")
	})
	return root, send, attach
}
