package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// Caption is small muted text with cross-fading changes.
func Caption(text string) ui.Element {
	c := ui.Current()
	return kit.Muted(text).FontSize(c.Theme().Rem(0.85)).ContentTransition(ui.ContentTransition{})
}
