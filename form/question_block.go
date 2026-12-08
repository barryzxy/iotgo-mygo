package form

import (
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuestionBlockOptions tune a QuestionBlock.
type QuestionBlockOptions struct {
	// Hint and Placeholder are copy; Max is 280 when zero.
	Hint, Placeholder string
	Max               int
}

// QuestionBlock asks a prompt with a hint and counted answer.
func QuestionBlock(prompt string, answer *string, o QuestionBlockOptions) ui.Element {
	c := ui.Current()
	if prompt == "" || answer == nil || o.Max < 0 {
		panic("form: QuestionBlock needs a prompt, an answer and a limit of 0 or more")
	}
	if o.Max == 0 {
		o.Max = 280
	}
	t := c.Theme()
	root := kit.Arrive(ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))), s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		edited(root, input.CountedField(prompt, answer, input.CountedFieldOptions{Placeholder: o.Placeholder, Max: o.Max}))
		if o.Hint != "" {
			kit.Muted(o.Hint).Style(s.FontSize(t.Rem(0.85)))
		}
	})
}
