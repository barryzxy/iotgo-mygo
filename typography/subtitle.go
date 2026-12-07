package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// Subtitle is muted text whose changes cross-fade.
func Subtitle(text string) ui.Element {
	return kit.Muted(text).ContentTransition(ui.ContentTransition{})
}
