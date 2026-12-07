package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// Subtitle is muted text whose changes cross-fade.
//
// 同 Title：收 ui.StringValue，文案才跟得上信号。
func Subtitle[V ui.StringValue](text V) ui.Element {
	return kit.Muted(text).ContentTransition(ui.ContentTransition{})
}
