package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Caption is small muted text with cross-fading changes.
func Caption(text string) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): .FontSize(c.Theme().Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return kit.Muted(text).Style(s.FontSize(c.Theme().Rem(0.85))).ContentTransition(ui.ContentTransition{})
}
