package typography

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InlineCode is monospace text on a surface pill.
//
// 同 Title：收 ui.StringValue，文案才跟得上信号。
func InlineCode[V ui.StringValue](text V) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Text(text).Style(s.AlignSelf(s.Start), s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.Padding(t.Space(0.5), t.Space(1)), s.Radius(999), s.Background(s.Palette.
		Surface)).ContentTransition(ui.ContentTransition{})
}
