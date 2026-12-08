package choice

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Option is a radio whose dot scales in.
func Option(label, value string, selected *ui.Signal[string]) ui.Element {
	c := ui.Current()
	if selected == nil || label == "" {
		panic(fmt.Sprintf("choice: Option %q needs a label and selection", label))
	}
	t := ui.Untrack(c.Theme)
	root := ui.RadioBase(selected, value).Label(label).Style(s.Gap(t.Space(2)))
	root.Children(func() {
		dot(func() bool { return selected.Get() == value })
		ui.Text(label)
	})
	kit.Change(root, sound.Select, func() {
		kit.Log("Option", "selected")
	})
	return root
}
