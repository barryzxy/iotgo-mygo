package typography

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KeyCombo presses its caps in sequence on a match.
func KeyCombo(labels []string, matched bool) ui.Element {
	c := ui.Current()
	if len(labels) == 0 {
		panic("typography: KeyCombo needs labels")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(1)))
	run := pressRun(root, matched)
	return root.Children(func() {
		for i, label := range labels {
			if i > 0 {
				kit.Muted("+")
			}
			keyCap(label, run, time.Duration(i)*60*time.Millisecond).Key(i)
		}
	})
}
