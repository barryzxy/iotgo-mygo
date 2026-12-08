package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KeyValuePair is one key and value row.
type KeyValuePair struct{ Key, Value string }

// KeyValue is one key and value pair; value cross-fades.
func KeyValue(key string, value func() string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
		kit.Muted(key).Style(s.Width(t.Rem(10)))
		ui.Text(value).Style(s.Grow(1)).ContentTransition(ui.ContentTransition{})
	})
}
