package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KeyValuePair is one key and value row.
type KeyValuePair struct{ Key, Value string }

// KeyValue is one key and value pair; value cross-fades.
func KeyValue(key, value string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
		// TODO(mygo 1.0): .Width(t.Rem(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(key).Style(s.Width(t.Rem(10)))
		ui.Text(value).Style(s.Grow(1)).ContentTransition(ui.ContentTransition{})
	})
}
