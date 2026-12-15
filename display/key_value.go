package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KeyValuePair 是一行键与值。
type KeyValuePair struct{ Key, Value string }

// KeyValue 是一对键与值；值交叉淡入。
func KeyValue(key string, value func() string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
		kit.Muted(key).Style(s.Width(t.Rem(10)))
		ui.Text(value).Style(s.Grow(1)).ContentTransition(ui.ContentTransition{})
	})
}
