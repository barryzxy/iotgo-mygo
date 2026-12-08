package form

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DirtyBarOptions tune a DirtyBar.
type DirtyBarOptions struct {
	// Message, Discard and Save are caller copy.
	Message, Discard, Save string
}

// DirtyBar slides up with Discard and Save while dirty. The flag is read every
// build, so the bar keeps its place and slides rather than being made anew for
// it.
func DirtyBar(dirty func() bool, o DirtyBarOptions) (root, discard, save ui.Element) {
	def(&o.Message, "Unsaved changes")
	def(&o.Discard, "Discard")
	def(&o.Save, "Save")
	root = ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip))
	root.Children(func() {
		discard, save = bar(dirty, func() { ui.Text(o.Message).Style(s.FontWeight(500)) }, o.Discard, o.Save)
	})
	kit.Click(discard, sound.Close, func() {
		kit.Log("DirtyBar", "discard")
	})
	kit.Click(save, sound.Success, func() {
		kit.Log("DirtyBar", "save")
	})
	return root, discard, save
}
