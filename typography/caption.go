package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Caption 是小号弱化文字，换内容时交叉淡入。
//
// 同 Title：收 ui.StringValue，文案才跟得上信号。
func Caption[V ui.StringValue](text V) ui.Element {
	c := ui.Current()
	return kit.Muted(text).Style(s.FontSize(ui.Untrack(c.Theme).Rem(0.85))).ContentTransition(ui.ContentTransition{})
}
