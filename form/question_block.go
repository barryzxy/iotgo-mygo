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
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	root := kit.Arrive(ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))), s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		edited(root, input.CountedField(prompt, answer, input.CountedFieldOptions{Placeholder: o.Placeholder, Max: o.Max}))
		if o.Hint != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Hint).Style(s.FontSize(t.Rem(0.85)))
		}
	})
}
