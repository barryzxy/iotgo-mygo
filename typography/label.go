package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LabelOptions tune a Label.
type LabelOptions struct {
	// Required shows a danger mark.
	Required bool
}

// Label is medium text with an optional required mark.
//
// 同 Title：收 ui.StringValue，文案才跟得上信号。必填星号仍按值判断，
// 它跟的是选项而不是内容，不需要绑定。
func Label[V ui.StringValue](text V, o LabelOptions) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.Gap(t.Space(1)), s.FontWeight(500)).Children(func() {
		ui.Text(text).ContentTransition(ui.ContentTransition{})
		if o.Required {
			mark := ui.Text("*").Style(s.TextColor(s.Palette.Danger))
			kit.Arrive(mark, s.Transform{Scale: 0.5}, 0)
		}
	})
}
