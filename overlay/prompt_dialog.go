package overlay

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// PromptDialogOptions tune a PromptDialog.
type PromptDialogOptions struct {
	Label, Cancel, Submit string
	// Submitted runs when the value landed in the host's pointer, on the
	// submit path alone — the same hook RenameDialog offers a host whose
	// view is assembled once and never re-reads that pointer.
	Submitted func()
	// Closed runs when the panel came down, submitted or not — the same
	// cleanup hook RenameDialog offers a host that keeps a target beside
	// the open flag.
	Closed func()
}

// PromptDialog asks for one line; value changes only on submit.
func PromptDialog(title string, value *string, open *bool, o PromptDialogOptions) (root, send ui.Element) {
	if title == "" || value == nil || open == nil {
		panic(fmt.Sprintf("overlay: PromptDialog %q needs a value and open", title))
	}
	def(&o.Label, title)
	def(&o.Cancel, "Cancel")
	def(&o.Submit, "Submit")
	return ask(asking{component: "PromptDialog", title: title, label: o.Label, cancel: o.Cancel, submit: o.Submit, submitted: o.Submitted, closed: o.Closed}, value, open)
}
