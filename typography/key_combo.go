package typography

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KeyCombo presses its caps in sequence while its caller says they matched.
func KeyCombo(labels []string, matched *ui.Signal[bool]) ui.Element {
	c := ui.Current()
	if len(labels) == 0 {
		panic("typography: KeyCombo needs labels")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Gap(t.Space(1)))
	// 每颗键帽盯着同一个信号，各自带递增的 Delay，于是一起按下时排成一道波浪。
	return root.Children(func() {
		for i, label := range labels {
			if i > 0 {
				kit.Muted("+")
			}
			keyCap(label, time.Duration(i)*60*time.Millisecond, matched).Key(i)
		}
	})
}
