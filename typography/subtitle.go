package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// Subtitle 是弱化文字，换内容时交叉淡入。
//
// 同 Title：收 ui.StringValue，文案才跟得上信号。
func Subtitle[V ui.StringValue](text V) ui.Element {
	return kit.Muted(text).ContentTransition(ui.ContentTransition{})
}
