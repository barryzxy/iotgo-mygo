package form

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ActionBarOptions tune an ActionBar.
type ActionBarOptions struct {
	// Save and Cancel are button copy.
	Save, Cancel string
}

// ActionBar scrolls content above a Save bar shown when dirty. The flag is read
// every build, so the bar keeps its place and slides rather than being made
// anew for it.
func ActionBar(dirty func() bool, o ActionBarOptions, content func()) (root, save, cancel ui.Element) {
	if content == nil {
		panic("form: ActionBar needs content")
	}
	def(&o.Save, "Save")
	def(&o.Cancel, "Cancel")
	root = ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip))
	root.Children(func() {
		layout.ScrollArea(layout.ScrollAreaOptions{}, content).Style(s.Grow(1))
		cancel, save = bar(dirty, func() {}, o.Cancel, o.Save)
	})
	kit.Click(save, sound.Success, func() {
		kit.Log("ActionBar", "save")
	})
	kit.Click(cancel, sound.Tap, func() {
		kit.Log("ActionBar", "cancel")
	})
	return root, save, cancel
}
