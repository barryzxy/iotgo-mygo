package choice

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Option is a radio whose dot scales in.
func Option(label, value string, selected *string) ui.Element {
	c := ui.Current()
	if selected == nil || label == "" {
		panic(fmt.Sprintf("choice: Option %q needs a label and selection", label))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.RadioBase(selected, value).Label(label).Style(s.Gap(t.Space(2)))
	on := *selected == value
	root.Children(func() {
		dot(root, on)
		ui.Text(label)
	})
	kit.Change(root, sound.Select, func() {
		kit.Log("Option", "selected")
	})
	return root
}
