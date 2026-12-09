package overlay

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// RenameDialogOptions tune a RenameDialog.
type RenameDialogOptions struct {
	Label, Cancel, Save string
	// Submitted runs when the draft landed in the host's name, on the
	// submit path alone: cancel, Escape and the dim leave it untouched. A
	// view assembled once cannot watch the name pointer it passed in, so a
	// host that commits the rename to a library needs this hook.
	Submitted func()
	// Closed runs when the panel came down, submitted or not: a host that
	// keeps which row the dialog is about clears that target here, since
	// its view is assembled once and would never notice the flag flipping.
	Closed func()
}

// RenameDialog edits a name, its stem selected.
func RenameDialog(title string, name *string, open *bool, o RenameDialogOptions) (root, send ui.Element) {
	if title == "" || name == nil || open == nil {
		panic(fmt.Sprintf("overlay: RenameDialog %q needs a name and open", title))
	}
	def(&o.Label, "Name")
	def(&o.Cancel, "Cancel")
	def(&o.Save, "Rename")
	return ask(asking{component: "RenameDialog", title: title, label: o.Label, cancel: o.Cancel, submit: o.Save, rename: true, submitted: o.Submitted, closed: o.Closed}, name, open)
}
