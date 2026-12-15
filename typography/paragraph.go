package typography

import "github.com/egoist/mygo/ui"

// Paragraph 是会自动换行的正文，换内容时交叉淡入。
//
// 同 Title：收 ui.StringValue，文案才跟得上信号。
func Paragraph[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).ContentTransition(ui.ContentTransition{})
}
