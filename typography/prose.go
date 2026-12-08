package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Prose spaces long-form paragraphs and fades in.
func Prose(paragraphs []string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Children(func() {
		for i, paragraph := range paragraphs {
			ui.Text(paragraph).Key(i).ContentTransition(ui.ContentTransition{})
		}
	})
	return kit.Arrive(root, s.Transform{}, 0)
}
